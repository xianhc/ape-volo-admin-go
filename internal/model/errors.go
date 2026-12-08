package model

import "errors"

// ErrRecordUnavailable 表示目标记录不存在或当前调用方不可见。
var ErrRecordUnavailable = errors.New("数据不存在或您无权查看！")
