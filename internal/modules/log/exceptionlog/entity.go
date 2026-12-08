package exceptionlog

import "github.com/xianhc/ape-volo-admin-go/internal/model"

// ExceptionLog 表示持久化到数据库的异常日志。
//
// 实体记录请求环境、异常消息和堆栈信息，不直接作为 HTTP 响应返回。
type ExceptionLog struct {
	model.RootKey
	Area                 string                `gorm:"comment:区域"`
	Controller           string                `gorm:"comment:控制器"`
	Action               string                `gorm:"comment:方法"`
	Method               string                `gorm:"comment:请求方式"`
	Description          string                `gorm:"comment:描述"`
	RequestUrl           string                `gorm:"comment:请求url"`
	RequestParameters    model.CustomFieldText `gorm:"comment:请求参数"`
	ExceptionMessage     string                `gorm:"comment:异常短信息"`
	ExceptionMessageFull model.CustomFieldText `gorm:"comment:异常完整信息"`
	ExceptionStack       model.CustomFieldText `gorm:"comment:异常堆栈信息"`
	LogLevel             int                   `gorm:"comment:等级"`
	RequestIp            string                `gorm:"comment:请求IP"`
	IpAddress            string                `gorm:"comment:IP所属真实地址"`
	UserAgent            string                `gorm:"comment:用户代理信息"`
	OperatingSystem      string                `gorm:"comment:操作系统"`
	DeviceType           string                `gorm:"comment:设备类型"`
	BrowserName          string                `gorm:"comment:浏览器名称"`
	Version              string                `gorm:"comment:浏览器版本"`
	CreatorName          string                `gorm:"comment:创建者账号"`
	model.BaseModel
	model.SoftDeleted
}

func (ExceptionLog) TableName() string { return "log_exception" }
