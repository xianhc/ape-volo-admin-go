package identity

import "github.com/xianhc/ape-volo-admin-go/internal/routeauth"

func Register(routes *routeauth.Group) {
	registerUser(routes)
	registerMenu(routes)
	registerRole(routes)
	registerOnlineUser(routes)
}
