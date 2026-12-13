# User Roles and Permissions
## 1. Role Definitions

| Role | General purpose | Order |
|---|---|---|
| Super Administrator | System ownership and unrestricted administrative access. | 100 |
| Administrator | Management of the system and its users, subject to permissions. | 75 |
| Support Agent | Handling customer support requests. | 50 |
| Customer | Creating and managing their own support tickets. | 0 |

## 2. Permissions Matrix

| Permission | Super Admin | Admin | Agent | Customer |
|---|---|---|---|---|
| Create tickets | Yes | Yes | Yes | Yes |
| View own tickets | Yes | Yes | Yes | Yes |
| View all tickets | Yes | Yes | No | No |
| View department tickets | Yes | Yes | Yes | No |
| Reply to tickets | Yes | Yes | Yes | Yes |
| Close and reopen tickets | Yes | Yes | Yes | Yes |
| Change ticket priority | Yes | Yes | Yes | No |
| Change ticket status | Yes | Yes | Yes | No |
| Transfer and unassign tickets | Yes | Yes | Yes | No |
| Change ticket department | Yes | Yes | Yes | No |
| Manage users | Yes | Yes | No | No |
| View users | Yes | Yes | No | No |
| Manage departments | Yes | Yes | No | No |
| View departments | Yes | Yes | Yes | No |
| Manage roles | Yes | No | No | No |
| Assign roles | Yes | Yes | No | No |
| View roles | Yes | Yes | No | No |
| View analytics | Yes | Yes | No | No |
| Manage branding | Yes | No | No | No |
| Manage SMTP | Yes | No | No | No |
| Assign tickets | Yes | Yes | Yes | No |
| Export user data | Yes | Yes | No | No |
| Manage email templates | Yes | Yes | No | No |
| Manage spam protection | Yes | Yes | No | No |
| Manage CAPTCHA | Yes | No | No | No |
| Manage blocked IPs and domains | Yes | Yes | No | No |
| Configure and restore backups | Yes | No | No | No |

## 3. Custom Roles
The system shall enforce users with **Manage roles** permission to create and manage roles below their own role order and with only permissions they possess. 

The system shall enforce users to not be able to change their own role. 

The system shall enforce users to only have 1 role at a time. 

The system shall assign the **Customer** role to a user if their role is deleted. 

The system shall ensure the permissions of the **Customer** role can't be modified. 

The system shall not allow users to modify roles equal or higher to their own.

The system shall not allow users to move a role position equal or higher to their own.

The system shall not allow users to modify permissions of their own role.

The system shall allow the **Customer** and **Super Administrator** roles to be renamed for display purposes, but shall prevent modifications of their permissions and hierarchy positions. 

The system shall only allow users with the **Assign roles** permission to assign roles to other users.

The system shall prevent users from assigning roles equal to or higher than their own role order, assigning roles containing permissions they do not possess, or changing the roles of users equal to or higher than themselves.  

## 4. Access Control Rules

| Access scope | Authorised resources |
|---|---|
| Own tickets | Tickets created by the authenticated user, regardless of department. |
| Department tickets | Tickets belonging to any department assigned to the authenticated support user. |
| All tickets | All tickets, regardless of ownership or department. |

The system shall deny access to protected resources and operations unless the authenticated user has been explicitly granted the required permissions.

The system shall enforce all permissions and resource access restrictions on the server side for every protected request.

The system shall require both the relevant action permission and the appropriate resource access scope before allowing an operation.

Support users shall only transfer tickets to eligible support users within the relevant department. 

Customers shall only be permitted to reply to, close and reopen their own tickets. Support users shall only close and reopen tickets assigned to themselves unless explicitly granted broader authority. 

## 5. Super Administrator Restrictions
The system shall prevent users modifying a **Super Administrator**. 

The system shall prevent a **Super Administrator** from deleting their account. 

The system shall use a command on the server to reset the **Super Administrator** password.

The system shall allow the **Super Administrator** account to be setup during the initial software setup.

The system shall allow the **Super Administrator** to modify their own profile. 

The system shall prevent the **Super Administrator** from being suspended or their role being modified. 

The system shall allow the **Super Administrator** to transfer their ownership to another user with a 2FA challenge. 

The system shall ensure that exactly one **Super Administrator** exists following the initial software setup. 

The system shall perform ownership transfers atomically, ensuring that the existing **Super Administrator** relinquishes their privileges when the new **Super Administrator** receives them.

The system shall require the existing **Super Administrator** to reauthenticate and complete a two-factor authentication challenge before transferring ownership.

The system shall provide a secure server-side recovery procedure for the **Super Administrator** in the event of lost two-factor authentication credentials.

All **Super Administrator** recovery operations and ownership transfers shall be recorded in the administrative audit log without exposing authentication secrets. 

The system shall prevent other users modifying the **Super Administrator**.
