package message

import (
	"github.com/xianhc/ape-volo-admin-go/internal/routeauth"
	"github.com/xianhc/ape-volo-admin-go/internal/router/message/email"
)

func Register(routes *routeauth.Group) {
	email.RegisterAccount(routes)
	email.RegisterTemplate(routes)
}
