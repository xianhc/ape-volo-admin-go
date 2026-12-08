package job

import (
	"context"
	"fmt"
	"time"

	"github.com/xianhc/ape-volo-admin-go/internal/global"
	"github.com/xianhc/ape-volo-admin-go/internal/modules/log/scheduledjoblog"
	"go.uber.org/zap"
)

// FuncType 定义函数类型
type FuncType func(context.Context) error

const builtinAssemblyName = "github.com/xianhc/ape-volo-admin-go/internal/job."

// taskFuncs 以任务配置中的 AssemblyName 和 ClassName 拼接值为执行键。
var taskFuncs = map[string]FuncType{
	builtinAssemblyName + "PrintTimeJob": PrintTimeJob,
	builtinAssemblyName + "SendEmailJob": SendEmailJob,
}

// Prepare 为启动注册与运行时注册提供同一执行入口。
func Prepare(task Definition) (FuncType, error) {
	fn := taskFuncs[task.AssemblyName+task.ClassName]
	if fn == nil {
		return nil, fmt.Errorf("作业函数不存在,请检查")
	}
	return func(ctx context.Context) (runErr error) {
		start := time.Now()
		defer func() {
			if r := recover(); r != nil {
				runErr = fmt.Errorf("任务 panic: %v", r)
			}
			if runErr == nil {
				runErr = ctx.Err()
			}
			if runErr != nil {
				global.Logger.Error("任务执行失败", zap.String("task", task.JobName), zap.Error(runErr))
			}
			(&scheduledjoblog.Service{}).Record(ctx, scheduledjoblog.Execution{
				JobId:        task.Id,
				JobName:      task.JobName,
				JobGroup:     task.JobGroup,
				AssemblyName: task.AssemblyName,
				ClassName:    task.ClassName,
				Cron:         task.Cron,
				RunParams:    task.RunParams,
			}, time.Since(start), runErr)
		}()
		return fn(ctx)
	}, nil
}
