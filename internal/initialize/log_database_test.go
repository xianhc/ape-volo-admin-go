package initialize

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/xianhc/ape-volo-admin-go/internal/config"
	"github.com/xianhc/ape-volo-admin-go/internal/global"
	"github.com/xianhc/ape-volo-admin-go/internal/model"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/exceptionlog"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/operatelog"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/scheduledjoblog"
	"github.com/xianhc/ape-volo-admin-go/internal/payloads/request"
	"github.com/xianhc/ape-volo-admin-go/internal/utils"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

func TestLogsInMainDatabase(t *testing.T) {
	oldConfig, oldLogger := global.Config, global.Logger
	t.Cleanup(func() {
		global.Config, global.Logger = oldConfig, oldLogger
	})
	global.Logger = zap.NewNop()
	global.Config = config.Server{
		System: config.System{MainDatabase: "main", IsInitTable: true},
		DataConnection: config.DataConnection{Connections: map[string]config.Connection{
			"main": {
				DbType: "sqlite", Enabled: true,
				GeneralDB: config.GeneralDB{Host: t.TempDir(), Dbname: "main", LogMode: "silent", MaxIdleConns: 1, MaxOpenConns: 1},
			},
			"unused": {DbType: "pgsql", Enabled: true},
		}},
		LogQueue: config.LogQueue{Capacity: 20, BatchSize: 10, WriteTimeoutSeconds: 5, ShutdownTimeoutSeconds: 5},
	}
	if err := Gorm(); err != nil {
		t.Fatalf("open only the main database: %v", err)
	}
	t.Cleanup(func() {
		if err := CloseDatabase(); err != nil {
			t.Error(err)
		}
	})
	if err := InitTable(); err != nil {
		t.Fatal(err)
	}
	if err := InitTable(); err != nil {
		t.Fatalf("initialize an existing main database: %v", err)
	}
	verifyLogSchema(t)

	ctx := t.Context()
	operate := &operatelog.Service{}
	exception := &exceptionlog.Service{}
	job := &scheduledjoblog.Service{}
	if err := StartLogWriters(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := StopLogWriters(); err != nil {
			t.Error(err)
		}
	})
	const creatorID int64 = 55
	operator := utils.WithOperatorID(ctx, creatorID)
	if err := operate.Create(operator, operatelog.OperateLog{Description: "current operation", ResponseData: "saved response"}); err != nil {
		t.Error(err)
	}
	if err := exception.Create(operator, exceptionlog.ExceptionLog{Description: "sample exception", ExceptionStack: "saved stack"}); err != nil {
		t.Error(err)
	}
	job.Record(ctx, scheduledjoblog.Execution{JobId: 17, JobName: "sample job", JobGroup: "nightly", RunParams: "saved parameters"}, time.Second, nil)
	if err := StopLogWriters(); err != nil {
		t.Fatal(err)
	}

	now := time.Now()
	previousDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 0, -2)
	history := []operatelog.OperateLog{
		{RootKey: model.RootKey{Id: 1}, BaseModel: model.BaseModel{CreationTime: model.Time{Time: previousDay}}, Description: "previous operation"},
		{RootKey: model.RootKey{Id: 2}, BaseModel: model.BaseModel{CreationTime: model.Time{Time: previousDay}}, SoftDeleted: model.SoftDeleted{IsDeleted: true}},
	}
	if err := global.Db.Create(&history).Error; err != nil {
		t.Fatal(err)
	}

	pagination := *request.NewPagination()
	current, total, err := operate.QueryByCurrent(operator, operatelog.QueryCurrentRequest{Pagination: pagination}, creatorID)
	if err != nil || total != 1 || len(current) != 1 || current[0].ResponseData != "saved response" {
		t.Fatalf("current user's operation logs: got %d rows, total %d, err %v", len(current), total, err)
	}
	filter := operatelog.QueryOperateLogRequest{}
	filter.PageIndex, filter.PageSize = 2, 1
	filter.Sorting = "description asc"
	filter.KeyWords = "operation"
	filter.CreateTime = []time.Time{previousDay, now}
	operations, total, err := operate.Query(ctx, filter)
	if err != nil || total != 2 || len(operations) != 1 || operations[0].Description != "previous operation" {
		t.Fatalf("filtered operation page: got %v, total %d, err %v", operations, total, err)
	}
	daily, err := operate.GetOperationNumber(ctx, 3)
	if err != nil || !slices.Equal(daily, []int{1, 0, 1}) {
		t.Errorf("daily operations: got %v, err %v", daily, err)
	}

	exceptionFilter := exceptionlog.QueryExceptionLogRequest{}
	exceptionFilter.Pagination = pagination
	exceptionFilter.KeyWords = "sample"
	exceptions, total, err := exception.Query(ctx, exceptionFilter)
	if err != nil || total != 1 || len(exceptions) != 1 || exceptions[0].ExceptionStack != "saved stack" {
		t.Errorf("exception logs: got %d rows, total %d, err %v", len(exceptions), total, err)
	}
	success := true
	jobs, total, err := job.Query(ctx, scheduledjoblog.QueryScheduledJobLogRequest{Pagination: pagination, JobGroup: "nightly", IsSuccess: &success})
	if err != nil || total != 1 || len(jobs) != 1 || jobs[0].RunParams != "saved parameters" || jobs[0].CreatorId != nil {
		t.Errorf("scheduled job logs: got %d rows, total %d, err %v", len(jobs), total, err)
	}
}

func verifyLogSchema(t *testing.T) {
	t.Helper()
	migrator := global.Db.Migrator()
	tables, err := migrator.GetTables()
	if err != nil {
		t.Fatal(err)
	}
	var logTables []string
	for _, table := range tables {
		if strings.HasPrefix(table, "log_") {
			logTables = append(logTables, table)
		}
	}
	slices.Sort(logTables)
	if !slices.Equal(logTables, []string{"log_exception", "log_job", "log_operate"}) {
		t.Fatalf("log tables in main database: got %v", logTables)
	}
	for table, indexColumns := range map[string]map[string][]string{
		"log_operate": {
			"idx_log_operate_time":         {"creation_time", "id"},
			"idx_log_operate_creator_time": {"creator_id", "creation_time", "id"},
		},
		"log_exception": {"idx_log_exception_time": {"creation_time", "id"}},
		"log_job": {
			"idx_log_job_time":         {"creation_time", "id"},
			"idx_log_job_group_time":   {"job_group", "creation_time", "id"},
			"idx_log_job_success_time": {"is_success", "creation_time", "id"},
		},
	} {
		columns, err := migrator.ColumnTypes(table)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range []string{"id", "creation_time", "creator_id", "is_deleted"} {
			if !slices.ContainsFunc(columns, func(col gorm.ColumnType) bool { return col.Name() == name }) {
				t.Errorf("%s has no column %s", table, name)
			}
		}
		indexes, err := migrator.GetIndexes(table)
		if err != nil {
			t.Fatal(err)
		}
		for name, want := range indexColumns {
			if !slices.ContainsFunc(indexes, func(index gorm.Index) bool {
				return index.Name() == name && slices.Equal(index.Columns(), want)
			}) {
				t.Errorf("%s has no index %s on %v", table, name, want)
			}
		}
	}
}
