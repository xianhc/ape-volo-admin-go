package router

import (
	"github.com/xianhc/ape-volo-admin-go/internal/routeauth"
	"github.com/xianhc/ape-volo-admin-go/internal/router/auth"
	"github.com/xianhc/ape-volo-admin-go/internal/router/identity"
	"github.com/xianhc/ape-volo-admin-go/internal/router/log"
	"github.com/xianhc/ape-volo-admin-go/internal/router/message"
	"github.com/xianhc/ape-volo-admin-go/internal/router/organization"
	"github.com/xianhc/ape-volo-admin-go/internal/router/queued"
	"github.com/xianhc/ape-volo-admin-go/internal/router/system"
)

// RegisterPrivate 按业务组挂载私有路由。
func RegisterPrivate(routes *routeauth.Group) {
	auth.RegisterPrivate(routes)
	identity.Register(routes)
	organization.Register(routes)
	system.Register(routes)
	log.Register(routes)
	message.Register(routes)
	queued.Register(routes)
}
