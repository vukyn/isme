package handlers

import (
	"strconv"

	idi "github.com/vukyn/isme/internal/di"
	"github.com/vukyn/isme/internal/domains/role/models"

	pkgCtx "github.com/vukyn/kuery/ctxv3"
	pkgErr "github.com/vukyn/kuery/http/errors"
	pkgHttp "github.com/vukyn/kuery/http/fiberv3"

	"github.com/gofiber/fiber/v3"
)

func ListRoles(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	listRequest := models.ListRequest{}
	if err := c.Bind().Query(&listRequest); err != nil {
		return pkgHttp.Err(c, pkgErr.InvalidRequest(err.Error()))
	}

	roles, err := uc.List(pkgCtx.NewContextFromFiberCtx(c), listRequest)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, roles)
}

func CreateRole(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	createRequest := models.CreateRequest{}
	if err := c.Bind().Body(&createRequest); err != nil {
		return pkgHttp.Err(c, pkgErr.InvalidRequest(err.Error()))
	}

	createResponse, err := uc.Create(pkgCtx.NewContextFromFiberCtx(c), createRequest)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, createResponse)
}

func GetRoleDetail(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	detailResponse, err := uc.GetDetail(pkgCtx.NewContextFromFiberCtx(c), c.Params("roleID"))
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, detailResponse)
}

func UpdateRole(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	updateRequest := models.UpdateRequest{}
	if err := c.Bind().Body(&updateRequest); err != nil {
		return pkgHttp.Err(c, pkgErr.InvalidRequest(err.Error()))
	}

	if err := uc.Update(pkgCtx.NewContextFromFiberCtx(c), c.Params("roleID"), updateRequest); err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, nil)
}

func DeleteRole(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	if err := uc.Delete(pkgCtx.NewContextFromFiberCtx(c), c.Params("roleID")); err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, nil)
}

func SetDefaultRole(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	if err := uc.SetDefault(pkgCtx.NewContextFromFiberCtx(c), c.Params("roleID")); err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, nil)
}

func ClearDefaultRole(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	if err := uc.ClearDefault(pkgCtx.NewContextFromFiberCtx(c), c.Params("roleID")); err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, nil)
}

func SetRolePermissions(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	setPermissionsRequest := models.SetPermissionsRequest{}
	if err := c.Bind().Body(&setPermissionsRequest); err != nil {
		return pkgHttp.Err(c, pkgErr.InvalidRequest(err.Error()))
	}

	if err := uc.SetPermissions(pkgCtx.NewContextFromFiberCtx(c), c.Params("roleID"), setPermissionsRequest); err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, nil)
}

func ListRoleMembers(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	listMembersRequest := models.ListMembersRequest{}
	if err := c.Bind().Query(&listMembersRequest); err != nil {
		return pkgHttp.Err(c, pkgErr.InvalidRequest(err.Error()))
	}

	listMembersResponse, err := uc.ListMembers(pkgCtx.NewContextFromFiberCtx(c), c.Params("roleID"), listMembersRequest)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, listMembersResponse)
}

func AddRoleMembers(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	addMembersRequest := models.AddMembersRequest{}
	if err := c.Bind().Body(&addMembersRequest); err != nil {
		return pkgHttp.Err(c, pkgErr.InvalidRequest(err.Error()))
	}

	if err := uc.AddMembers(pkgCtx.NewContextFromFiberCtx(c), c.Params("roleID"), addMembersRequest); err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, nil)
}

func RemoveRoleMember(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	var appServiceID *string
	if appServiceIDQuery := c.Query("app_service_id"); appServiceIDQuery != "" {
		appServiceID = &appServiceIDQuery
	}

	if err := uc.RemoveMember(pkgCtx.NewContextFromFiberCtx(c), c.Params("roleID"), c.Params("userID"), appServiceID); err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, nil)
}

func ListPermissions(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	listPermissionsRequest := models.ListPermissionsRequest{}
	if err := c.Bind().Query(&listPermissionsRequest); err != nil {
		return pkgHttp.Err(c, pkgErr.InvalidRequest(err.Error()))
	}

	permissions, err := uc.ListPermissions(pkgCtx.NewContextFromFiberCtx(c), listPermissionsRequest)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, permissions)
}

func CreatePermissions(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	createPermissionsRequest := models.CreatePermissionsRequest{}
	if err := c.Bind().Body(&createPermissionsRequest); err != nil {
		return pkgHttp.Err(c, pkgErr.InvalidRequest(err.Error()))
	}

	permissions, err := uc.CreatePermissions(pkgCtx.NewContextFromFiberCtx(c), createPermissionsRequest)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, permissions)
}

func UpdatePermissionAppearance(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	updateAppearanceRequest := models.UpdatePermissionAppearanceRequest{}
	if err := c.Bind().Body(&updateAppearanceRequest); err != nil {
		return pkgHttp.Err(c, pkgErr.InvalidRequest(err.Error()))
	}

	if err := uc.UpdatePermissionAppearance(pkgCtx.NewContextFromFiberCtx(c), updateAppearanceRequest); err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, nil)
}

func DeletePermission(c fiber.Ctx) error {
	ctn := pkgCtx.GetDiContainerRequestFromFiberCtx(c)

	uc, err := idi.GetRoleUsecase(ctn)
	if err != nil {
		return pkgHttp.Err(c, err)
	}

	permissionID, err := strconv.ParseInt(c.Params("permissionID"), 10, 64)
	if err != nil {
		return pkgHttp.Err(c, pkgErr.InvalidRequest("invalid permission id"))
	}

	if err := uc.DeletePermission(pkgCtx.NewContextFromFiberCtx(c), permissionID); err != nil {
		return pkgHttp.Err(c, err)
	}

	return pkgHttp.OK(c, nil)
}
