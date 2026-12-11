package iraaccess

import (
	"context"
	"fmt"
	"os"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"gopkg.in/yaml.v2"

	authzv1 "github.com/bhusha-n/iraaccess-client/v2/proto/authzv1"
)

type (
	Action = authzv1.Action
	Role   = authzv1.AdminRole
)

const (
	ActionView   = authzv1.Action_ACTION_VIEW
	ActionCreate = authzv1.Action_ACTION_CREATE
	ActionUpdate = authzv1.Action_ACTION_UPDATE
	ActionDelete = authzv1.Action_ACTION_DELETE

	RoleTenantAdmin = authzv1.AdminRole_ADMIN_ROLE_TENANT_ADMIN
	RoleSuperAdmin  = authzv1.AdminRole_ADMIN_ROLE_SUPER_ADMIN
)

type iraIAMConfig struct {
	ClientID string `yaml:"client_id"`
	IamURL   string `yaml:"iam_url"`
}

type Client struct {
	conn     *grpc.ClientConn
	api      authzv1.AccessManagerClient
	clientID string
}

type RolePermission struct {
	ResourceType string   `json:"resource_type"`
	Actions      []Action `json:"actions"`
}

type ListRolesResult struct {
	RoleIDs []string
}

type GetRoleDetailsResult struct {
	RoleID      string
	Permissions []RolePermission
}

type GetRoleMembersResult struct {
	RoleID   string
	TenantID string
	UserIDs  []string
}

type UserAccessTreeResult struct {
	UserID       string
	Application  *ApplicationAccess
	Applications []ApplicationAccess
}

type ApplicationAccess struct {
	AppID   string
	Role    string
	Tenants []TenantAccess
}

type TenantAccess struct {
	TenantID      string
	Role          string
	Roles         []RoleAccess
	ResourceTypes []ResourceTypeAccess
}

type RoleAccess struct {
	RoleID        string
	ResourceTypes []ResourceTypeAccess
}

type ResourceTypeAccess struct {
	ResourceType string
	Actions      []string
}

func InitializeIraAccess(ira_auth string) (*Client, error) {
	data, err := os.ReadFile(ira_auth)
	if err != nil {
		return nil, fmt.Errorf("failed to read %s: %w", ira_auth, err)
	}

	var cfg iraIAMConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse %s: %w", ira_auth, err)
	}

	if cfg.ClientID == "" || cfg.IamURL == "" {
		return nil, fmt.Errorf(
			"%s must set client_id and iam_url",
			ira_auth,
		)
	}

	conn, err := grpc.NewClient(
		cfg.IamURL,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create gRPC client for %s: %w", cfg.IamURL, err)
	}

	return &Client{
		conn:     conn,
		api:      authzv1.NewAccessManagerClient(conn),
		clientID: cfg.ClientID,
	}, nil
}

func (c *Client) Close() error {
	if c == nil || c.conn == nil {
		return nil
	}
	return c.conn.Close()
}

func (c *Client) authed(ctx context.Context) context.Context {
	return metadata.AppendToOutgoingContext(
		ctx,
		"client_id", c.clientID,
	)
}

func (c *Client) AssignSuperAdmin(ctx context.Context, targetAppID, userID, grantedBy string) error {
	return c.setRole(
		ctx, targetAppID, "", userID, RoleSuperAdmin, grantedBy,
	)
}

func (c *Client) AssignTenantAdmin(ctx context.Context, targetAppID, tenantID, userID, grantedBy string) error {
	return c.setRole(
		ctx, targetAppID, tenantID, userID, RoleTenantAdmin, grantedBy,
	)
}

func (c *Client) RemoveSuperAdmin(ctx context.Context, targetAppID, userID, deletedBy string) error {
	return c.removeRole(
		ctx, targetAppID, "", userID, RoleSuperAdmin, deletedBy,
	)
}

func (c *Client) RemoveTenantAdmin(ctx context.Context, targetAppID, tenantID, userID, deletedBy string) error {
	return c.removeRole(
		ctx, targetAppID, tenantID, userID, RoleTenantAdmin, deletedBy,
	)
}

func (c *Client) setRole(ctx context.Context, targetAppID, tenantID, userID string, role Role, grantedBy string) error {
	resp, err := c.api.SetRole(c.authed(ctx), &authzv1.SetRoleRequest{
		TargetAppId: targetAppID,
		TenantId:    tenantID,
		UserId:      userID,
		Role:        role,
		GrantedBy:   grantedBy,
	})
	if err != nil {
		return err
	}

	if !resp.GetSuccess() {
		return fmt.Errorf("IAM service did not successfully assign role %s", role)
	}

	return nil
}

func (c *Client) removeRole(ctx context.Context, targetAppID string, tenantID string, userID string, role Role, deletedBy string) error {
	resp, err := c.api.RemoveRole(c.authed(ctx), &authzv1.RemoveRoleRequest{
		TargetAppId: targetAppID,
		TenantId:    tenantID,
		UserId:      userID,
		Role:        role,
		DeletedBy:   deletedBy,
	})
	if err != nil {
		return err
	}

	if !resp.GetSuccess() {
		return fmt.Errorf("IAM service did not successfully remove role %s", role)
	}

	return nil
}

func (c *Client) CheckAccess(ctx context.Context, userID string, tenantID string, resourceType string, action Action) (bool, error) {
	resp, err := c.api.CheckAccess(c.authed(ctx), &authzv1.CheckAccessRequest{
		UserId:       userID,
		TenantId:     tenantID,
		ResourceType: resourceType,
		Action:       action,
	})
	if err != nil {
		return false, err
	}

	return resp.GetAllowed(), nil
}

func (c *Client) GetUserAccessTree(ctx context.Context, userID, targetAppID, targetTenantID string, targetAppsAll, targetTenantsAll bool, requestedBY string) (*UserAccessTreeResult, error) {

	resp, err := c.api.GetUserAccessTree(
		c.authed(ctx),
		&authzv1.GetUserAccessTreeRequest{
			UserId:           userID,
			TargetAppId:      targetAppID,
			TargetAppsAll:    targetAppsAll,
			TargetTenantId:   targetTenantID,
			TargetTenantsAll: targetTenantsAll,
			RequestedBy:      requestedBY,
		},
	)
	if err != nil {
		return nil, err
	}

	result := &UserAccessTreeResult{
		UserID:       resp.GetUserId(),
		Applications: make([]ApplicationAccess, 0, len(resp.GetApplications())),
	}

	convertApplication := func(app *authzv1.ApplicationAccess) ApplicationAccess {

		application := ApplicationAccess{
			AppID:   app.GetAppId(),
			Tenants: make([]TenantAccess, 0, len(app.GetTenants())),
		}

		if app.Role != nil {
			application.Role = app.Role.String()
		}

		for _, tenant := range app.GetTenants() {
			tenantAccess := TenantAccess{
				TenantID: tenant.GetTenantId(),
			}

			if tenant.Role != nil {
				tenantAccess.Role = tenant.Role.String()
			}

			for _, role := range tenant.GetRoles() {
				roleAccess := RoleAccess{
					RoleID: role.GetRoleId(),
				}

				for _, resource := range role.GetResourceTypes() {
					resourceAccess := ResourceTypeAccess{
						ResourceType: resource.GetResourceType(),
					}

					for _, action := range resource.GetActions() {
						resourceAccess.Actions = append(
							resourceAccess.Actions,
							action.String(),
						)
					}

					roleAccess.ResourceTypes = append(
						roleAccess.ResourceTypes,
						resourceAccess,
					)
				}

				tenantAccess.Roles = append(
					tenantAccess.Roles,
					roleAccess,
				)
			}

			for _, resource := range tenant.GetResourceTypes() {
				effectiveAccess := ResourceTypeAccess{
					ResourceType: resource.GetResourceType(),
				}

				for _, action := range resource.GetActions() {
					effectiveAccess.Actions = append(
						effectiveAccess.Actions,
						action.String(),
					)
				}

				tenantAccess.ResourceTypes = append(
					tenantAccess.ResourceTypes,
					effectiveAccess,
				)
			}

			application.Tenants = append(
				application.Tenants,
				tenantAccess,
			)
		}

		return application
	}

	if app := resp.GetApplication(); app != nil {
		application := convertApplication(app)
		result.Application = &application
	}

	for _, app := range resp.GetApplications() {
		result.Applications = append(
			result.Applications,
			convertApplication(app),
		)
	}

	return result, nil
}

func (c *Client) CreateRole(ctx context.Context, targetAppID, roleID string, permissions []RolePermission, createdBy string) error {
	resp, err := c.api.CreateRole(
		c.authed(ctx),
		&authzv1.CreateRoleRequest{
			TargetAppId: targetAppID,
			RoleId:      roleID,
			Permissions: toProtoRolePermissions(permissions),
			CreatedBy:   createdBy,
		},
	)
	if err != nil {
		return err
	}

	if !resp.GetSuccess() {
		return fmt.Errorf("IAM service did not successfully create role %s", roleID)
	}

	return nil
}

func (c *Client) UpdateRole(ctx context.Context, targetAppID, roleID string, permissions []RolePermission, updatedBy string) error {
	resp, err := c.api.UpdateRole(
		c.authed(ctx),
		&authzv1.UpdateRoleRequest{
			TargetAppId: targetAppID,
			RoleId:      roleID,
			Permissions: toProtoRolePermissions(permissions),
			UpdatedBy:   updatedBy,
		},
	)
	if err != nil {
		return err
	}

	if !resp.GetSuccess() {
		return fmt.Errorf("IAM service did not successfully update role %s", roleID)
	}

	return nil
}

func (c *Client) DeleteRole(ctx context.Context, targetAppID, roleID, deletedBy string) error {
	resp, err := c.api.DeleteRole(
		c.authed(ctx),
		&authzv1.DeleteRoleRequest{
			TargetAppId: targetAppID,
			RoleId:      roleID,
			DeletedBy:   deletedBy,
		},
	)
	if err != nil {
		return err
	}

	if !resp.GetSuccess() {
		return fmt.Errorf("IAM service did not successfully delete role %s", roleID)
	}

	return nil
}

func (c *Client) ListRoles(ctx context.Context, targetAppID, requestedBy string) (*ListRolesResult, error) {
	resp, err := c.api.ListRoles(
		c.authed(ctx),
		&authzv1.ListRolesRequest{
			TargetAppId: targetAppID,
			RequestedBy: requestedBy,
		},
	)
	if err != nil {
		return nil, err
	}

	result := &ListRolesResult{
		RoleIDs: make([]string, 0, len(resp.GetRoles())),
	}

	for _, role := range resp.GetRoles() {
		result.RoleIDs = append(result.RoleIDs, role.GetRoleId())
	}

	return result, nil
}

func (c *Client) GetRoleDetails(ctx context.Context, targetAppID, roleID, requestedBy string) (*GetRoleDetailsResult, error) {
	resp, err := c.api.GetRoleDetails(
		c.authed(ctx),
		&authzv1.GetRoleRequest{
			TargetAppId: targetAppID,
			RoleId:      roleID,
			RequestedBy: requestedBy,
		},
	)
	if err != nil {
		return nil, err
	}

	result := &GetRoleDetailsResult{
		RoleID: resp.GetRoleId(),
	}

	for _, permission := range resp.GetPermissions() {
		result.Permissions = append(result.Permissions, RolePermission{
			ResourceType: permission.GetResourceType(),
			Actions:      permission.GetActions(),
		})
	}

	return result, nil
}

func (c *Client) GetRoleMembers(ctx context.Context, targetAppID, roleID, tenantID, requestedBy string) (*GetRoleMembersResult, error) {
	resp, err := c.api.GetRoleMembers(c.authed(ctx), &authzv1.GetRoleMembersRequest{
		TargetAppId: targetAppID,
		RoleId:      roleID,
		TenantId:    tenantID,
		RequestedBy: requestedBy,
	},
	)
	if err != nil {
		return nil, err
	}

	return &GetRoleMembersResult{
		RoleID:   resp.GetRoleId(),
		TenantID: resp.GetTenantId(),
		UserIDs:  resp.GetUserIds(),
	}, nil
}

func toProtoRolePermissions(permissions []RolePermission) []*authzv1.RolePermission {
	result := make([]*authzv1.RolePermission, 0, len(permissions))

	for _, permission := range permissions {
		result = append(result, &authzv1.RolePermission{
			ResourceType: permission.ResourceType,
			Actions:      permission.Actions,
		})
	}

	return result
}

func (c *Client) AssignUserToRole(ctx context.Context, targetAppID, tenantID, roleID, userID, grantedBy string) error {
	resp, err := c.api.AssignUserToRole(
		c.authed(ctx),
		&authzv1.AssignUserToRoleRequest{
			TargetAppId: targetAppID,
			TenantId:    tenantID,
			RoleId:      roleID,
			UserId:      userID,
			GrantedBy:   grantedBy,
		},
	)
	if err != nil {
		return err
	}

	if !resp.GetSuccess() {
		return fmt.Errorf(
			"IAM service did not successfully assign user %s to role %s", userID, roleID)
	}

	return nil
}

func (c *Client) RemoveUserFromRole(ctx context.Context, targetAppID, tenantID, roleID, userID, deletedBy string) error {
	resp, err := c.api.RemoveUserFromRole(
		c.authed(ctx),
		&authzv1.RemoveUserFromRoleRequest{
			TargetAppId: targetAppID,
			TenantId:    tenantID,
			RoleId:      roleID,
			UserId:      userID,
			DeletedBy:   deletedBy,
		},
	)
	if err != nil {
		return err
	}

	if !resp.GetSuccess() {
		return fmt.Errorf(
			"IAM service did not successfully remove user %s from role %s", userID, roleID,
		)
	}

	return nil
}

func (c *Client) ListSuperAdminsInApp(ctx context.Context, targetAppID, requestedBy string) (*authzv1.ListSuperAdminsResponse, error) {
	return c.api.ListSuperAdmins(
		c.authed(ctx),
		&authzv1.ListSuperAdminsRequest{
			TargetAppId: targetAppID,
			RequestedBy: requestedBy,
		},
	)
}

func (c *Client) ListTenantAdminsInApp(ctx context.Context, targetAppID, tenantID, requestedBy string) (*authzv1.ListTenantAdminsResponse, error) {
	return c.api.ListTenantAdmins(
		c.authed(ctx),
		&authzv1.ListTenantAdminsRequest{
			TargetAppId: targetAppID,
			TenantId:    tenantID,
			RequestedBy: requestedBy,
		},
	)
}

func (c *Client) CreateTenant(ctx context.Context, targetAppID, tenantID, createdBy string) error {
	resp, err := c.api.CreateTenant(
		c.authed(ctx),
		&authzv1.CreateTenantRequest{
			TargetAppId: targetAppID,
			TenantId:    tenantID,
			CreatedBy:   createdBy,
		},
	)
	if err != nil {
		return err
	}

	if !resp.GetSuccess() {
		return fmt.Errorf("IAM service did not successfully create tenant %s", tenantID)
	}

	return nil
}

func (c *Client) DeleteTenant(ctx context.Context, targetAppID, tenantID, deleteddBy string) error {
	resp, err := c.api.DeleteTenant(
		c.authed(ctx),
		&authzv1.DeleteTenantRequest{
			TargetAppId: targetAppID,
			TenantId:    tenantID,
			DeletedBy:   deleteddBy,
		},
	)
	if err != nil {
		return err
	}

	if !resp.GetSuccess() {
		return fmt.Errorf("IAM service did not successfully delete tenant %s", tenantID)
	}

	return nil
}

func (c *Client) ListUserTenants(ctx context.Context, userID string) ([]string, error) {
	resp, err := c.api.ListUserTenants(
		c.authed(ctx),
		&authzv1.ListUserTenantsRequest{
			UserId: userID,
		})

	if err != nil {
		return nil, err
	}
	return resp.GetTenantIds(), nil
}

func (c *Client) ListApplicationTenants(ctx context.Context, targetApp, requestedBy string) ([]string, error) {
	resp, err := c.api.ListApplicationTenants(
		c.authed(ctx),
		&authzv1.ListApplicationTenantsRequest{
			TargetAppId: targetApp,
			RequestedBy: requestedBy,
		})

	if err != nil {
		return nil, err
	}
	return resp.GetTenantIds(), nil
}

func ParseAction(value string) (Action, bool) {
	action, ok := authzv1.Action_value["ACTION_"+value]
	if !ok {
		return Action(0), false
	}

	return Action(action), true
}
