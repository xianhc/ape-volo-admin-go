package system

import "github.com/xianhc/ape-volo-admin-go/internal/routeauth"

func Register(routes *routeauth.Group) {
	registerDict(routes)
	registerDictDetail(routes)
	registerSetting(routes)
	registerAppSecret(routes)
	registerFileRecord(routes)
	registerServerResources(routes)
	registerJob(routes)
}
