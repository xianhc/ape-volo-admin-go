package log

import "github.com/xianhc/ape-volo-admin-go/internal/routeauth"

func Register(routes *routeauth.Group) {
	registerAuditLog(routes)
	registerExceptionLog(routes)
	registerScheduledJobLog(routes)
}
