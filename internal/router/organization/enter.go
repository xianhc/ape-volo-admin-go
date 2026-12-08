package organization

import "github.com/xianhc/ape-volo-admin-go/internal/routeauth"

func Register(routes *routeauth.Group) {
	registerDepartment(routes)
	registerPosition(routes)
}
