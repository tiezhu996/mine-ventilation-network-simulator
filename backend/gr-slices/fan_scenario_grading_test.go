package slices

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"gorm.io/datatypes"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"mine-ventilation-network-simulator/backend/internal/constants"
	"mine-ventilation-network-simulator/backend/internal/dto"
	"mine-ventilation-network-simulator/backend/internal/model"
	"mine-ventilation-network-simulator/backend/internal/repository"
	"mine-ventilation-network-simulator/backend/internal/service"
)

func gradingDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file:fan_scenario_grading_"+sanitizeTestName(t.Name())+"?mode=memory&cache=shared"), &gorm.Config{TranslateError: true})
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	if err := db.AutoMigrate(&model.FanScenario{}, &model.AuditEvent{}); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	return db
}

func gradingCurve() datatypes.JSON {
	raw, _ := json.Marshal([]dto.FanCurvePoint{{FlowM3S: 0, PressurePa: 900}, {FlowM3S: 30, PressurePa: 600}})
	return datatypes.JSON(raw)
}

func gradingCreate(t *testing.T, repo *repository.FanScenarioRepository, name, status string) *model.FanScenario {
	t.Helper()
	scenario := &model.FanScenario{
		Name: name, Description: "grading scenario", FanCurveJSON: gradingCurve(),
		OperatingMode: "normal", ScenarioStatus: status, SolverTolerance: 0.02,
		MaxIterations: 80, Version: 1,
	}
	if err := repo.Create(context.Background(), scenario, repository.AuditRecord{RequestID: "grading", ActorID: 1, ActorEmail: "g@x.local", Action: "grading.create", EntityType: "fan_scenario"}); err != nil {
		t.Fatalf("create scenario: %v", err)
	}
	return scenario
}

func gradingSvc(db *gorm.DB) *service.FanScenarioService {
	return service.NewFanScenarioService(repository.NewFanScenarioRepository(db))
}

func TestScenarioFindIsolation(t *testing.T) {
	db := gradingDB(t)
	repo := repository.NewFanScenarioRepository(db)
	svc := gradingSvc(db)
	a := gradingCreate(t, repo, "Alpha", string(constants.ScenarioStatusDraft))
	b := gradingCreate(t, repo, "Beta", string(constants.ScenarioStatusDraft))

	first, err := svc.Get(context.Background(), a.ID)
	if err != nil {
		t.Fatalf("get first: %v", err)
	}
	if _, err := svc.Get(context.Background(), b.ID); err != nil {
		t.Fatalf("get second: %v", err)
	}
	if first.Name != "Alpha" || first.ID != a.ID {
		t.Fatalf("first result was mutated by later lookup: got id=%d name=%q", first.ID, first.Name)
	}
}

func TestScenarioListIsolation(t *testing.T) {
	db := gradingDB(t)
	repo := repository.NewFanScenarioRepository(db)
	svc := gradingSvc(db)
	gradingCreate(t, repo, "DraftOne", string(constants.ScenarioStatusDraft))
	gradingCreate(t, repo, "ApprovedOne", string(constants.ScenarioStatusApproved))

	first, _, _, _, err := svc.List(context.Background(), dto.ScenarioListQuery{Page: 1, PageSize: 25, Status: string(constants.ScenarioStatusDraft)})
	if err != nil {
		t.Fatalf("list first: %v", err)
	}
	if len(first) != 1 {
		t.Fatalf("expected one draft, got %d", len(first))
	}
	draftName := first[0].Name

	if _, _, _, _, err := svc.List(context.Background(), dto.ScenarioListQuery{Page: 1, PageSize: 25, Status: string(constants.ScenarioStatusApproved)}); err != nil {
		t.Fatalf("list second: %v", err)
	}
	if first[0].Name != draftName {
		t.Fatalf("first list result was overwritten by second list: got %q want %q", first[0].Name, draftName)
	}
}

func TestScenarioTransitionIsolation(t *testing.T) {
	db := gradingDB(t)
	repo := repository.NewFanScenarioRepository(db)
	svc := gradingSvc(db)
	a := gradingCreate(t, repo, "Alpha", string(constants.ScenarioStatusDraft))
	b := gradingCreate(t, repo, "Beta", string(constants.ScenarioStatusDraft))
	actor := service.Actor{ID: 1, Email: "engineer@mine.local", Role: string(constants.RoleEngineer)}

	first, err := svc.Transition(context.Background(), a.ID, dto.TransitionScenarioRequest{
		TargetStatus: string(constants.ScenarioStatusPendingReview), Version: 1,
	}, actor)
	if err != nil {
		t.Fatalf("transition first: %v", err)
	}
	if _, err := svc.Transition(context.Background(), b.ID, dto.TransitionScenarioRequest{
		TargetStatus: string(constants.ScenarioStatusPendingReview), Version: 1,
	}, actor); err != nil {
		t.Fatalf("transition second: %v", err)
	}
	if first.ID != a.ID || first.ScenarioStatus != string(constants.ScenarioStatusPendingReview) {
		t.Fatalf("first transition result was mutated: got id=%d status=%q", first.ID, first.ScenarioStatus)
	}
}

func TestScenarioListConcurrentTotal(t *testing.T) {
	db := gradingDB(t)
	repo := repository.NewFanScenarioRepository(db)
	svc := gradingSvc(db)
	gradingCreate(t, repo, "DraftOne", string(constants.ScenarioStatusDraft))
	gradingCreate(t, repo, "DraftTwo", string(constants.ScenarioStatusDraft))
	gradingCreate(t, repo, "ApprovedOne", string(constants.ScenarioStatusApproved))

	start := make(chan struct{})
	var wg sync.WaitGroup
	results := make([]int64, 4)
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			for j := 0; j < 20; j++ {
				if i%2 == 0 {
					_, total, _, _, _ := svc.List(context.Background(), dto.ScenarioListQuery{Page: 1, PageSize: 25, Status: string(constants.ScenarioStatusDraft)})
					results[i] = total
				} else {
					_, total, _, _, _ := svc.List(context.Background(), dto.ScenarioListQuery{Page: 1, PageSize: 25, Status: string(constants.ScenarioStatusApproved)})
					results[i] = total
				}
			}
		}(i)
	}
	close(start)
	wg.Wait()
	for i := 0; i < 4; i++ {
		want := int64(2)
		if i%2 == 1 {
			want = 1
		}
		if results[i] != want {
			t.Fatalf("worker %d got total %d want %d", i, results[i], want)
		}
	}
}

func sanitizeTestName(name string) string {
	var b strings.Builder
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}