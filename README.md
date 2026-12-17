# IraAccess Client

**Centralized, multi-tenant authorization for Go applications.**

`iraaccess-client` is a Go client library for integrating applications with the IraAccess Access Management Service through gRPC.

It provides APIs for managing application-level custom roles, tenant-specific role assignments, administrative roles, tenant management, and resource-level authorization.

## What's New

This release introduces an application-scoped, role-based authorization model.

### Major Features

| Feature | Description |
|---|---|
| Application Isolation | Authorization is managed independently for each application. |
| Super Admin | Application-wide administrative privileges. |
| Tenant Admin | Administrative privileges restricted to an assigned tenant. |
| Custom Roles | Define reusable roles at the application level. |
| Role Permissions | Configure permissions using resource types and actions. |
| Tenant Role Assignment | Assign application-defined roles to users within specific tenants. |
| Role Management | Create, update, delete, list, and retrieve role details. |
| Role Members | Retrieve users assigned to a role within a tenant. |
| Access Checking | Check whether a user can perform an action on a resource type. |
| Access Tree | Retrieve a user's application, tenant, role, and permission structure. |
| Tenant Management | Create, delete, and list user-associated tenants. |
| Admin Listing | List application Super Admins and tenant-specific Admins. |

---

## 1. Authorization Architecture

IraAccess separates administrative roles from application-defined custom roles.

### Administrative Roles

**Super Admin**

- Has application-wide administrative privileges.
- Can administer access across tenants within the application.
- Can assign and remove administrative roles, subject to IAM authorization rules.

**Tenant Admin**

- Has administrative privileges within an assigned tenant.
- Its tenant-level assignment does not grant administrative access to other tenants.
- Is managed separately from custom permission roles.

### Custom Roles

Custom roles are defined at the application level and can be reused across multiple tenants.

Each custom role contains resource-type permissions and the actions allowed on those resource types.

For example:

```text
Application: web_shub
│
├── Administrative Roles
│   ├── Super Admin
│   └── Tenant Admin
│
├── Custom Role Definitions
│   ├── Developer
│   │   ├── Dialplan: VIEW, UPDATE
│   │   └── Extension: VIEW, CREATE
│   │
│   └── Viewer
│       ├── Dialplan: VIEW
│       └── Extension: VIEW
│
├── Tenant A
│   ├── User 001 → Developer
│   └── User 002 → Viewer
│
└── Tenant B
    ├── User 003 → Developer
    └── User 004 → Viewer
```

**Role definitions are application-scoped, while user-to-role assignments are tenant-scoped.**

This allows the same role definition to be reused across multiple tenants without duplicating its permissions.

### Resource Permissions

Permissions are configured using resource types and actions.

| Action | Description |
|---|---|
| `ActionView` | View resources. |
| `ActionCreate` | Create resources. |
| `ActionUpdate` | Update resources. |
| `ActionDelete` | Delete resources. |

A role can contain multiple resource types, each with its own permitted actions.

Example:

```go
permissions := []ira.RolePermission{
    {
        ResourceType: "dialplan",
        Actions: []ira.Action{
            ira.ActionView,
            ira.ActionUpdate,
        },
    },
    {
        ResourceType: "extension",
        Actions: []ira.Action{
            ira.ActionView,
            ira.ActionCreate,
        },
    },
}
```

---

## 2. Installation

Install the client:

```bash
go get github.com/bhusha-n/iraaccess-client@latest
go mod tidy
```

Import the package:

```go
import ira "github.com/bhusha-n/iraaccess-client"
```

---

## 3. Configuration

The IraAccess client uses the existing `ira-auth.yaml` configuration file of the integrating application.

Add the `iam_url` parameter to the existing configuration:

```yaml
iam_url: "localhost:50051"
```

**Note:** There is no need to create a separate configuration file for IraAccess. Simply add `iam_url` to your existing `ira-auth.yaml` file and ensure it points to the IraAccess gRPC server.

### Configuration Fields

| Field | Description |
|---|---|
| `client_id` | Client identifier registered with IraAccess. |
| `iam_url` | Host and port of the IraAccess gRPC server. |

The client attaches the configured `client_id` to outgoing gRPC requests using request metadata.

---

## 4. Initialize the Client

Initialize the client by providing the YAML configuration file path.

```go
package main

import (
    "log"

    ira "github.com/bhusha-n/iraaccess-client"
)

func main() {
    client, err := ira.InitializeIraAccess("ira-auth.yaml")
    if err != nil {
        log.Fatalf("failed to initialize IraAccess: %v", err)
    }
    defer client.Close()

    log.Println("IraAccess client initialized")
}
```

Use `Close()` to release the underlying gRPC connection when the application shuts down.

---

## 5. Administrative Role Management

Administrative roles are managed separately from application-defined custom roles.

### Assign Super Admin

Assign application-wide administrative privileges to a user.

```go
err := client.AssignSuperAdmin(
    ctx,
    "web_shub",
    "user-001",
    "system-admin",
)
if err != nil {
    log.Printf("failed to assign super admin: %v", err)
}
```

### Assign Tenant Admin

Assign administrative privileges within a specific tenant.

```go
err := client.AssignTenantAdmin(
    ctx,
    "web_shub",
    "tenant-001",
    "user-002",
    "system-admin",
)
if err != nil {
    log.Printf("failed to assign tenant admin: %v", err)
}
```

### Remove Super Admin

```go
err := client.RemoveSuperAdmin(
    ctx,
    "web_shub",
    "user-001",
    "system-admin",
)
if err != nil {
    log.Printf("failed to remove super admin: %v", err)
}
```

### Remove Tenant Admin

```go
err := client.RemoveTenantAdmin(
    ctx,
    "web_shub",
    "tenant-001",
    "user-002",
    "system-admin",
)
if err != nil {
    log.Printf("failed to remove tenant admin: %v", err)
}
```

---

## 6. Custom Role Management

Custom roles are created at the application level and can be assigned to users across different tenants.

### Create Role

Create a custom role with resource-type permissions.

```go
permissions := []ira.RolePermission{
    {
        ResourceType: "dialplan",
        Actions: []ira.Action{
            ira.ActionView,
            ira.ActionUpdate,
        },
    },
    {
        ResourceType: "extension",
        Actions: []ira.Action{
            ira.ActionView,
            ira.ActionCreate,
        },
    },
}

err := client.CreateRole(
    ctx,
    "web_shub",
    "developer",
    permissions,
    "system-admin",
)
if err != nil {
    log.Printf("failed to create role: %v", err)
}
```

### Update Role

Update the permissions associated with an existing role.

```go
permissions := []ira.RolePermission{
    {
        ResourceType: "dialplan",
        Actions: []ira.Action{
            ira.ActionView,
        },
    },
}

err := client.UpdateRole(
    ctx,
    "web_shub",
    "developer",
    permissions,
    "system-admin",
)
if err != nil {
    log.Printf("failed to update role: %v", err)
}
```

### Delete Role

```go
err := client.DeleteRole(
    ctx,
    "web_shub",
    "developer",
    "system-admin",
)
if err != nil {
    log.Printf("failed to delete role: %v", err)
}
```

### List Roles

Retrieve the custom role IDs defined for an application.

```go
roles, err := client.ListRoles(
    ctx,
    "web_shub",
    "system-admin",
)
if err != nil {
    log.Printf("failed to list roles: %v", err)
    return
}

for _, roleID := range roles.RoleIDs {
    log.Println("Role:", roleID)
}
```

### Get Role Details

Retrieve the permissions configured for a particular role.

```go
role, err := client.GetRoleDetails(
    ctx,
    "web_shub",
    "developer",
    "system-admin",
)
if err != nil {
    log.Printf("failed to get role details: %v", err)
    return
}

log.Println("Role ID:", role.RoleID)

for _, permission := range role.Permissions {
    log.Println("Resource:", permission.ResourceType)

    for _, action := range permission.Actions {
        log.Println("Action:", action)
    }
}
```

---

## 7. Role Assignments

Custom role definitions are application-scoped. Assignments are made within a specific tenant.

### Assign User to Role

Assign a user to an application-defined custom role within a tenant.

```go
err := client.AssignUserToRole(
    ctx,
    "web_shub",
    "tenant-001",
    "developer",
    "user-001",
    "tenant-admin",
)
if err != nil {
    log.Printf("failed to assign user to role: %v", err)
}
```

### Parameters

| Parameter | Description |
|---|---|
| `targetAppID` | Application containing the role definition. |
| `tenantID` | Tenant receiving the assignment. |
| `roleID` | Application-defined role identifier. |
| `userID` | User receiving the role. |
| `grantedBy` | Identity of the actor granting the role. |

### Remove User from Role

Remove a user's custom role assignment within a tenant.

```go
err := client.RemoveUserFromRole(
    ctx,
    "web_shub",
    "tenant-001",
    "developer",
    "user-001",
    "tenant-admin",
)
if err != nil {
    log.Printf("failed to remove user from role: %v", err)
}
```

### Get Role Members

Retrieve users assigned to a particular role within a tenant.

```go
members, err := client.GetRoleMembers(
    ctx,
    "web_shub",
    "developer",
    "tenant-001",
    "system-admin",
)
if err != nil {
    log.Printf("failed to get role members: %v", err)
    return
}

log.Println("Role:", members.RoleID)
log.Println("Tenant:", members.TenantID)

for _, userID := range members.UserIDs {
    log.Println("User:", userID)
}
```

---

## 8. Check Resource Access

Use `CheckAccess` to verify whether a user can perform an action on a resource type within a tenant.

```go
allowed, err := client.CheckAccess(
    ctx,
    "user-001",
    "tenant-001",
    "dialplan",
    ira.ActionUpdate,
)
if err != nil {
    log.Printf("access check failed: %v", err)
    return
}

if allowed {
    log.Println("Access granted")
} else {
    log.Println("Access denied")
}
```

### Parameters

| Parameter | Description |
|---|---|
| `ctx` | Request context. |
| `userID` | User whose access is being checked. |
| `tenantID` | Tenant containing the resource type. |
| `resourceType` | Resource type being accessed. |
| `action` | Requested action. |

The application identity is derived from the authenticated client configuration.

**Important:** Perform authorization checks on your backend before allowing a protected operation.

---

## 9. Get User Access Tree

Use `GetUserAccessTree` to retrieve a user's access structure across applications and tenants.

```go
accessTree, err := client.GetUserAccessTree(
    ctx,
    "user-001",
    "web_shub",
    "tenant-001",
    false,
    false,
    "system-admin",
)
if err != nil {
    log.Printf("failed to retrieve access tree: %v", err)
    return
}

log.Println("User:", accessTree.UserID)

if accessTree.Application != nil {
    log.Println("Application:", accessTree.Application.AppID)
    log.Println("Application role:", accessTree.Application.Role)
}

for _, app := range accessTree.Applications {
    log.Println("Application:", app.AppID)

    for _, tenant := range app.Tenants {
        log.Println("Tenant:", tenant.TenantID)
    }
}
```

### Parameters

| Parameter | Description |
|---|---|
| `userID` | User whose access structure is requested. |
| `targetAppID` | Application identifier to retrieve. |
| `targetTenantID` | Tenant identifier to retrieve. |
| `targetAppsAll` | Whether to request all accessible applications. |
| `targetTenantsAll` | Whether to request all accessible tenants. |
| `requestedBy` | Identity of the requesting actor. |

The result provides the user's access information, including:

- User ID.
- Application information.
- Application administrative role, when present.
- Tenant information.
- Tenant administrative role, when present.
- Custom roles assigned within each tenant.
- Resource types and permitted actions.
- Tenant-level resource-type permissions.

The access tree can be used for:

- Building access-management dashboards.
- Displaying user permissions.
- Building dynamic navigation menus.
- Showing application and tenant access.
- Reviewing assigned custom roles.

---

## 10. Administrative User Listing

### List Super Admins

Retrieve Super Admin users for an application.

```go
admins, err := client.ListSuperAdminsInApp(
    ctx,
    "web_shub",
    "system-admin",
)
if err != nil {
    log.Printf("failed to list super admins: %v", err)
    return
}

for _, userID := range admins.GetUserIds() {
    log.Println("Super Admin:", userID)
}
```

### List Tenant Admins

Retrieve Tenant Admin users for a particular tenant.

```go
admins, err := client.ListTenantAdminsInApp(
    ctx,
    "web_shub",
    "tenant-001",
    "system-admin",
)
if err != nil {
    log.Printf("failed to list tenant admins: %v", err)
    return
}

for _, userID := range admins.GetUserIds() {
    log.Println("Tenant Admin:", userID)
}
```

---

## 11. Tenant Management

### Create Tenant

Create a tenant within an application.

```go
err := client.CreateTenant(
    ctx,
    "web_shub",
    "tenant-001",
    "system-admin",
)
if err != nil {
    log.Printf("failed to create tenant: %v", err)
}
```

### Delete Tenant

```go
err := client.DeleteTenant(
    ctx,
    "web_shub",
    "tenant-001",
    "system-admin",
)
if err != nil {
    log.Printf("failed to delete tenant: %v", err)
}
```

### List User Tenants

Retrieve tenant IDs associated with a user in an application.

```go
tenants, err := client.ListUserTenants(
    ctx,
    "user-001",
)
if err != nil {
    log.Printf("failed to list user tenants: %v", err)
    return
}

for _, tenantID := range tenants {
    log.Println("Tenant:", tenantID)
}
```

---

## 12. Parse Actions

Use `ParseAction` to convert an action string into its corresponding `Action` enum.

```go
action, ok := ira.ParseAction("VIEW")
if !ok {
    log.Println("invalid action")
    return
}

log.Println("Parsed action:", action)
```

### Supported Values

- `VIEW`
- `CREATE`
- `UPDATE`
- `DELETE`

---

## 13. Complete Example

The following example demonstrates client initialization, custom role creation, role assignment, access checking, and retrieving role and user access information.

```go
package main

import (
    "context"
    "log"
    "time"

    ira "github.com/bhusha-n/iraaccess-client"
)

func main() {
    client, err := ira.InitializeIraAccess("config/iraaccess.yaml")
    if err != nil {
        log.Fatalf("initialization failed: %v", err)
    }
    defer client.Close()

    ctx, cancel := context.WithTimeout(
        context.Background(),
        15*time.Second,
    )
    defer cancel()

    // 1. Create a custom role.
    permissions := []ira.RolePermission{
        {
            ResourceType: "dialplan",
            Actions: []ira.Action{
                ira.ActionView,
                ira.ActionUpdate,
            },
        },
        {
            ResourceType: "extension",
            Actions: []ira.Action{
                ira.ActionView,
            },
        },
    }

    err = client.CreateRole(
        ctx,
        "web_shub",
        "developer",
        permissions,
        "system-admin",
    )
    if err != nil {
        log.Printf("CreateRole: %v", err)
        return
    }

    // 2. Assign the role to a user within a tenant.
    err = client.AssignUserToRole(
        ctx,
        "web_shub",
        "tenant-001",
        "developer",
        "user-001",
        "tenant-admin",
    )
    if err != nil {
        log.Printf("AssignUserToRole: %v", err)
        return
    }

    // 3. Check resource-type access.
    allowed, err := client.CheckAccess(
        ctx,
        "user-001",
        "tenant-001",
        "dialplan",
        ira.ActionUpdate,
    )
    if err != nil {
        log.Printf("CheckAccess: %v", err)
        return
    }

    log.Printf("Update permission: %t", allowed)

    // 4. Retrieve role details.
    role, err := client.GetRoleDetails(
        ctx,
        "web_shub",
        "developer",
        "system-admin",
    )
    if err != nil {
        log.Printf("GetRoleDetails: %v", err)
        return
    }

    log.Printf("Role details: %+v", role)

    // 5. Retrieve role members within the tenant.
    members, err := client.GetRoleMembers(
        ctx,
        "web_shub",
        "developer",
        "tenant-001",
        "system-admin",
    )
    if err != nil {
        log.Printf("GetRoleMembers: %v", err)
        return
    }

    log.Printf("Role members: %+v", members)

    // 6. Retrieve the user's access tree.
    accessTree, err := client.GetUserAccessTree(
        ctx,
        "user-001",
        "web_shub",
        "tenant-001",
        false,
        false,
        "system-admin",
    )
    if err != nil {
        log.Printf("GetUserAccessTree: %v", err)
        return
    }

    log.Printf("User access tree: %+v", accessTree)

    log.Println("IraAccess operations completed")
}
```

---

## 14. Error Handling

The client returns errors from the underlying gRPC service.

Common gRPC error categories include:

| gRPC Code | Meaning |
|---|---|
| `InvalidArgument` | Invalid request parameters. |
| `Unauthenticated` | Invalid or missing client credentials. |
| `PermissionDenied` | Client or requesting actor is not authorized. |
| `NotFound` | Requested entity does not exist. |
| `AlreadyExists` | Requested entity or assignment already exists. |
| `Internal` | Unexpected server-side error. |
| `Unavailable` | IAM service is unavailable. |

Always handle returned errors before proceeding with protected operations.

---

## 15. Client API Reference

### Initialization and Lifecycle

| Method | Description |
|---|---|
| `InitializeIraAccess(path)` | Initialize the client from a YAML configuration file. |
| `Close()` | Close the underlying gRPC connection. |

### Administrative Roles

| Method | Description |
|---|---|
| `AssignSuperAdmin(...)` | Assign application Super Admin privileges. |
| `AssignTenantAdmin(...)` | Assign Tenant Admin privileges. |
| `RemoveSuperAdmin(...)` | Remove application Super Admin privileges. |
| `RemoveTenantAdmin(...)` | Remove Tenant Admin privileges. |
| `ListSuperAdminsInApp(...)` | List application Super Admins. |
| `ListTenantAdminsInApp(...)` | List Tenant Admins for a tenant. |

### Custom Role Management

| Method | Description |
|---|---|
| `CreateRole(...)` | Create an application-level custom role. |
| `UpdateRole(...)` | Update custom role permissions. |
| `DeleteRole(...)` | Delete a custom role. |
| `ListRoles(...)` | List application role IDs. |
| `GetRoleDetails(...)` | Retrieve custom role permissions. |
| `GetRoleMembers(...)` | Retrieve role members within a tenant. |

### Role Assignments

| Method | Description |
|---|---|
| `AssignUserToRole(...)` | Assign a custom role to a user within a tenant. |
| `RemoveUserFromRole(...)` | Remove a user's custom role assignment. |

### Authorization

| Method | Description |
|---|---|
| `CheckAccess(...)` | Check a user's permission to perform an action on a resource type. |
| `GetUserAccessTree(...)` | Retrieve a user's application and tenant access structure. |

### Tenant Management

| Method | Description |
|---|---|
| `CreateTenant(...)` | Create a tenant within an application. |
| `DeleteTenant(...)` | Delete a tenant from an application. |
| `ListUserTenants(...)` | List tenants associated with a user. |

### Utilities

| Method | Description |
|---|---|
| `ParseAction(value)` | Convert an action string into an `Action` enum. |

---

## 16. Security Considerations

- Keep the configured `client_id` confidential.
- Do not expose client credentials or IAM connection details to frontend applications.
- Perform authorization checks on your backend before executing protected operations.
- Supply `grantedBy`, `deletedBy`, `createdBy`, `updatedBy`, and `requestedBy` using the authenticated identity from your application's authentication layer.
- Do not blindly trust actor identities supplied by end users.
- Use TLS for gRPC communication in production.

**Transport security:** The current client implementation uses insecure gRPC transport credentials. Configure TLS before using it in production environments.

---

## 17. Project Information

| Property | Value |
|---|---|
| Repository | `https://github.com/bhusha-n/iraaccess-client` |
| Language | Go |
| Configuration | YAML |
| Communication | gRPC |
| Authorization Model | Application-scoped custom roles with tenant-specific assignments |

---

## 18. Python SDK

The IraAccess client is also available as a Python SDK.

### Installation

Install the Python client directly from GitHub:

``` bash
pip install git+https://github.com/bhusha-n/iraaccess-client.git
```

The package installs its required dependencies (`grpcio`, `protobuf`,
and `PyYAML`) automatically.

### Usage

Import `IraAccessClient` and initialize it using your `ira-auth.yaml`
configuration file:

``` python
from iraaccess import IraAccessClient

client = IraAccessClient.initialize_ira_access("ira-auth.yaml")

try:
    tenants = client.list_user_tenants("USER_ID")

    for tenant in tenants:
        print(tenant)

finally:
    client.close()
```

Replace `USER_ID` with the ID of the user whose associated tenants you
want to retrieve.

The `ira-auth.yaml` file must contain the `client_id` and `iam_url`
fields described in the Configuration section.

------------------------------------------------------------------------

**IraAccess — Centralized Authorization. Application Isolation. Role-Based Access Control.**
