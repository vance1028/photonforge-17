package integration

import (
	"context"
	"io"
	"log/slog"
	"testing"
	"time"

	"photonforge-calibration/internal/repository"
	"photonforge-calibration/internal/service"
	"photonforge-calibration/internal/worker"
)

func TestAssignmentWorkerLeavesEndedAssignmentsQueued(t *testing.T) {
	pool, ctx := openDatabase(t)
	defer pool.Close()
	calibration_operator := insertCalibrationOperator(t, ctx, pool, "chip_lot_calibration_operator")
	now := time.Now().UTC()
	svc := service.New(repository.NewPostgres(pool))
	case_record, err := svc.CreateTestProgram(ctx, service.RequestMeta{RequestID: "assignment"}, service.CreateTestProgramRequest{Code: "ENDED-PLAN", Name: "Ended", Timezone: "UTC", StartsAt: now.Add(-2 * time.Hour), EndsAt: now.Add(time.Hour), CreatedBy: calibration_operator, ChipLots: []repository.ChipLotInput{{Code: "ENDED-SITE", TestbedSlot: "A", RequiredCycles: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	assignment := repository.NewAssignment(case_record.TestProgram.ID, case_record.ChipLotIDs[0], calibration_operator, now.Add(-2*time.Hour), now.Add(-time.Hour))
	if err := repository.NewPostgres(pool).CreateAssignment(ctx, assignment); err != nil {
		t.Fatal(err)
	}
	runCtx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(50 * time.Millisecond); cancel() }()
	_ = worker.NewAssignmentWorker(repository.NewPostgres(pool), time.Hour, slog.New(slog.NewTextHandler(io.Discard, nil)), nil).Run(runCtx)
	var status string
	if err := pool.QueryRow(ctx, "SELECT status FROM assignments WHERE id=$1", assignment.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "queued" {
		t.Fatalf("status=%s", status)
	}
}
