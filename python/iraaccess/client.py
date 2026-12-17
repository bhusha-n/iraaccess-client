
from dataclasses import dataclass, field
from pathlib import Path

import grpc
import yaml

from .proto.authzv1 import authz_pb2 as pb
from .proto.authzv1 import authz_pb2_grpc as pb_grpc


# Enum aliases and constants
Action = pb.Action
Role = pb.AdminRole

ACTION_VIEW = pb.ACTION_VIEW
ACTION_CREATE = pb.ACTION_CREATE
ACTION_UPDATE = pb.ACTION_UPDATE
ACTION_DELETE = pb.ACTION_DELETE

ROLE_TENANT_ADMIN = pb.ADMIN_ROLE_TENANT_ADMIN
ROLE_SUPER_ADMIN = pb.ADMIN_ROLE_SUPER_ADMIN


@dataclass
class RolePermission:
    resource_type: str
    actions: list[int] = field(default_factory=list)


@dataclass
class ListRolesResult:
    role_ids: list[str] = field(default_factory=list)


@dataclass
class GetRoleDetailsResult:
    role_id: str
    permissions: list[RolePermission] = field(default_factory=list)


@dataclass
class GetRoleMembersResult:
    role_id: str
    tenant_id: str
    user_ids: list[str] = field(default_factory=list)


@dataclass
class ResourceTypeAccess:
    resource_type: str
    actions: list[str] = field(default_factory=list)


@dataclass
class RoleAccess:
    role_id: str
    resource_types: list[ResourceTypeAccess] = field(default_factory=list)


@dataclass
class TenantAccess:
    tenant_id: str
    role: str = ""
    roles: list[RoleAccess] = field(default_factory=list)
    resource_types: list[ResourceTypeAccess] = field(default_factory=list)


@dataclass
class ApplicationAccess:
    app_id: str
    role: str = ""
    tenants: list[TenantAccess] = field(default_factory=list)


@dataclass
class UserAccessTreeResult:
    user_id: str
    application: ApplicationAccess | None = None
    applications: list[ApplicationAccess] = field(default_factory=list)


class IraAccessClient:

    def __init__(self, iam_url: str, client_id: str):
        self._client_id = client_id
        self._channel = grpc.insecure_channel(iam_url)
        self._stub = pb_grpc.AccessManagerStub(self._channel)

    @classmethod
    def initialize_ira_access(cls, ira_auth: str) -> "IraAccessClient":
        config_path = Path(ira_auth)

        try:
            with config_path.open("r", encoding="utf-8") as file:
                config = yaml.safe_load(file) or {}
        except OSError as exc:
            raise RuntimeError(
                f"Failed to read {ira_auth}: {exc}"
            ) from exc
        except yaml.YAMLError as exc:
            raise RuntimeError(
                f"Failed to parse {ira_auth}: {exc}"
            ) from exc

        client_id = config.get("client_id")
        iam_url = config.get("iam_url")

        if not client_id or not iam_url:
            raise ValueError(
                f"{ira_auth} must set client_id and iam_url"
            )

        return cls(iam_url, client_id)

    def close(self):
        if self._channel is not None:
            self._channel.close()

    def _metadata(self):
        return (("client_id", self._client_id),)

    def _call(self, method, request):
        return method(request, metadata=self._metadata())

    # Administrative roles

    def assign_super_admin(self, target_app_id, user_id, granted_by):
        return self._set_role(
            target_app_id, "", user_id,
            ROLE_SUPER_ADMIN, granted_by
        )

    def assign_tenant_admin(
        self, target_app_id, tenant_id, user_id, granted_by
    ):
        return self._set_role(
            target_app_id, tenant_id, user_id,
            ROLE_TENANT_ADMIN, granted_by
        )

    def remove_super_admin(self, target_app_id, user_id, deleted_by):
        return self._remove_role(
            target_app_id, "", user_id,
            ROLE_SUPER_ADMIN, deleted_by
        )

    def remove_tenant_admin(
        self, target_app_id, tenant_id, user_id, deleted_by
    ):
        return self._remove_role(
            target_app_id, tenant_id, user_id,
            ROLE_TENANT_ADMIN, deleted_by
        )

    def _set_role(
        self, target_app_id, tenant_id, user_id, role, granted_by
    ):
        response = self._call(
            self._stub.SetRole,
            pb.SetRoleRequest(
                target_app_id=target_app_id,
                tenant_id=tenant_id,
                user_id=user_id,
                role=role,
                granted_by=granted_by,
            ),
        )

        if not response.success:
            raise RuntimeError(
                f"IAM service did not successfully assign role {role}"
            )

    def _remove_role(
        self, target_app_id, tenant_id, user_id, role, deleted_by
    ):
        response = self._call(
            self._stub.RemoveRole,
            pb.RemoveRoleRequest(
                target_app_id=target_app_id,
                tenant_id=tenant_id,
                user_id=user_id,
                role=role,
                deleted_by=deleted_by,
            ),
        )

        if not response.success:
            raise RuntimeError(
                f"IAM service did not successfully remove role {role}"
            )

    # Authorization

    def check_access(
        self, user_id, tenant_id, resource_type, action
    ):
        response = self._call(
            self._stub.CheckAccess,
            pb.CheckAccessRequest(
                user_id=user_id,
                tenant_id=tenant_id,
                resource_type=resource_type,
                action=action,
            ),
        )

        return response.allowed

    # User access tree

    def get_user_access_tree(
        self,
        user_id,
        target_app_id="",
        target_tenant_id="",
        target_apps_all=False,
        target_tenants_all=False,
        requested_by="",
    ):
        response = self._call(
            self._stub.GetUserAccessTree,
            pb.GetUserAccessTreeRequest(
                user_id=user_id,
                target_app_id=target_app_id,
                target_tenant_id=target_tenant_id,
                target_apps_all=target_apps_all,
                target_tenants_all=target_tenants_all,
                requested_by=requested_by,
            ),
        )

        def convert_resource(resource):
            return ResourceTypeAccess(
                resource_type=resource.resource_type,
                actions=[
                    pb.Action.Name(action)
                    for action in resource.actions
                ],
            )

        def convert_application(app):
            application = ApplicationAccess(
                app_id=app.app_id,
                role=(
                    pb.AdminRole.Name(app.role)
                    if app.HasField("role") else ""
                ),
            )

            for tenant in app.tenants:
                tenant_access = TenantAccess(
                    tenant_id=tenant.tenant_id,
                    role=(
                        pb.AdminRole.Name(tenant.role)
                        if tenant.HasField("role") else ""
                    ),
                )

                for role in tenant.roles:
                    tenant_access.roles.append(
                        RoleAccess(
                            role_id=role.role_id,
                            resource_types=[
                                convert_resource(resource)
                                for resource in role.resource_types
                            ],
                        )
                    )

                tenant_access.resource_types = [
                    convert_resource(resource)
                    for resource in tenant.resource_types
                ]

                application.tenants.append(tenant_access)

            return application

        result = UserAccessTreeResult(user_id=response.user_id)

        if response.HasField("application"):
            result.application = convert_application(
                response.application
            )

        result.applications = [
            convert_application(app)
            for app in response.applications
        ]

        return result

    # Application roles

    @staticmethod
    def _to_proto_permissions(permissions):
        return [
            pb.RolePermission(
                resource_type=permission.resource_type,
                actions=permission.actions,
            )
            for permission in permissions
        ]

    def create_role(
        self, target_app_id, role_id, permissions, created_by
    ):
        response = self._call(
            self._stub.CreateRole,
            pb.CreateRoleRequest(
                target_app_id=target_app_id,
                role_id=role_id,
                permissions=self._to_proto_permissions(permissions),
                created_by=created_by,
            ),
        )

        if not response.success:
            raise RuntimeError(
                f"IAM service did not successfully create role {role_id}"
            )

    def update_role(
        self, target_app_id, role_id, permissions, updated_by
    ):
        response = self._call(
            self._stub.UpdateRole,
            pb.UpdateRoleRequest(
                target_app_id=target_app_id,
                role_id=role_id,
                permissions=self._to_proto_permissions(permissions),
                updated_by=updated_by,
            ),
        )

        if not response.success:
            raise RuntimeError(
                f"IAM service did not successfully update role {role_id}"
            )

    def delete_role(self, target_app_id, role_id, deleted_by):
        response = self._call(
            self._stub.DeleteRole,
            pb.DeleteRoleRequest(
                target_app_id=target_app_id,
                role_id=role_id,
                deleted_by=deleted_by,
            ),
        )

        if not response.success:
            raise RuntimeError(
                f"IAM service did not successfully delete role {role_id}"
            )

    def list_roles(self, target_app_id, requested_by):
        response = self._call(
            self._stub.ListRoles,
            pb.ListRolesRequest(
                target_app_id=target_app_id,
                requested_by=requested_by,
            ),
        )

        return ListRolesResult(
            role_ids=[role.role_id for role in response.roles]
        )

    def get_role_details(self, target_app_id, role_id, requested_by):
        response = self._call(
            self._stub.GetRoleDetails,
            pb.GetRoleRequest(
                target_app_id=target_app_id,
                role_id=role_id,
                requested_by=requested_by,
            ),
        )

        return GetRoleDetailsResult(
            role_id=response.role_id,
            permissions=[
                RolePermission(
                    resource_type=permission.resource_type,
                    actions=list(permission.actions),
                )
                for permission in response.permissions
            ],
        )

    def get_role_members(
        self, target_app_id, role_id, tenant_id, requested_by
    ):
        response = self._call(
            self._stub.GetRoleMembers,
            pb.GetRoleMembersRequest(
                target_app_id=target_app_id,
                role_id=role_id,
                tenant_id=tenant_id,
                requested_by=requested_by,
            ),
        )

        return GetRoleMembersResult(
            role_id=response.role_id,
            tenant_id=response.tenant_id,
            user_ids=list(response.user_ids),
        )

    # Tenant-specific role assignments

    def assign_user_to_role(
        self, target_app_id, tenant_id, role_id, user_id, granted_by
    ):
        response = self._call(
            self._stub.AssignUserToRole,
            pb.AssignUserToRoleRequest(
                target_app_id=target_app_id,
                tenant_id=tenant_id,
                role_id=role_id,
                user_id=user_id,
                granted_by=granted_by,
            ),
        )

        if not response.success:
            raise RuntimeError(
                f"IAM service did not successfully assign "
                f"user {user_id} to role {role_id}"
            )

    def remove_user_from_role(
        self, target_app_id, tenant_id, role_id, user_id, deleted_by
    ):
        response = self._call(
            self._stub.RemoveUserFromRole,
            pb.RemoveUserFromRoleRequest(
                target_app_id=target_app_id,
                tenant_id=tenant_id,
                role_id=role_id,
                user_id=user_id,
                deleted_by=deleted_by,
            ),
        )

        if not response.success:
            raise RuntimeError(
                f"IAM service did not successfully remove "
                f"user {user_id} from role {role_id}"
            )

    # Administrative user listing

    def list_super_admins_in_app(self, target_app_id, requested_by):
        return self._call(
            self._stub.ListSuperAdmins,
            pb.ListSuperAdminsRequest(
                target_app_id=target_app_id,
                requested_by=requested_by,
            ),
        )

    def list_tenant_admins_in_app(
        self, target_app_id, tenant_id, requested_by
    ):
        return self._call(
            self._stub.ListTenantAdmins,
            pb.ListTenantAdminsRequest(
                target_app_id=target_app_id,
                tenant_id=tenant_id,
                requested_by=requested_by,
            ),
        )

    # Tenant management

    def create_tenant(self, target_app_id, tenant_id, created_by):
        response = self._call(
            self._stub.CreateTenant,
            pb.CreateTenantRequest(
                target_app_id=target_app_id,
                tenant_id=tenant_id,
                created_by=created_by,
            ),
        )

        if not response.success:
            raise RuntimeError(
                f"IAM service did not successfully create tenant {tenant_id}"
            )

    def delete_tenant(self, target_app_id, tenant_id, deleted_by):
        response = self._call(
            self._stub.DeleteTenant,
            pb.DeleteTenantRequest(
                target_app_id=target_app_id,
                tenant_id=tenant_id,
                deleted_by=deleted_by,
            ),
        )

        if not response.success:
            raise RuntimeError(
                f"IAM service did not successfully delete tenant {tenant_id}"
            )

    def list_user_tenants(self, user_id):
        response = self._call(
            self._stub.ListUserTenants,
            pb.ListUserTenantsRequest(user_id=user_id),
        )

        return list(response.tenant_ids)

    def list_application_tenants(self, target_app_id, requested_by):
        response = self._call(
            self._stub.ListApplicationTenants,
            pb.ListApplicationTenantsRequest(
                target_app_id=target_app_id,
                requested_by=requested_by,
            ),
        )

        return list(response.tenant_ids)


def parse_action(value: str):
    enum_name = f"ACTION_{value.upper()}"

    try:
        return pb.Action.Value(enum_name)
    except ValueError:
        return None
