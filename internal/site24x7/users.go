package site24x7

import "strconv"

// UserRoleName names a user_role (Constants > Site24x7 User Access Constants).
func UserRoleName(code int) string {
	switch code {
	case 0:
		return "no_access"
	case 1:
		return "super_admin"
	case 2:
		return "admin"
	case 3:
		return "operator"
	case 4:
		return "billing_contact"
	case 5:
		return "spokesperson"
	case 6:
		return "hosting_provider"
	case 10:
		return "read_only"
	}
	return strconv.Itoa(code)
}

// UserRoleNames lists the role names, for --role help.
func UserRoleNames() []string {
	return []string{"no_access", "super_admin", "admin", "operator", "billing_contact", "spokesperson", "hosting_provider", "read_only"}
}

// ProductName names a product_id (Constants > Product Constants).
func ProductName(code int) string {
	switch code {
	case 0:
		return "site24x7"
	case 1:
		return "statusiq"
	case 2:
		return "cloudspend"
	}
	return strconv.Itoa(code)
}

// User is the compact form of a user. The email address appears only when
// asked for; the mobile number never does.
type User struct {
	ID         string   `json:"id" yaml:"id"`
	Name       string   `json:"name" yaml:"name"`
	Role       string   `json:"role" yaml:"role"`
	UserGroups []string `json:"user_groups" yaml:"user_groups"`
	NotifyBy   []string `json:"notify_by" yaml:"notify_by"`
	IsContact  bool     `json:"is_contact" yaml:"is_contact"`
	Invited    bool     `json:"invited" yaml:"invited"`
	Email      string   `json:"email,omitempty" yaml:"email,omitempty"`
}

// UserColumns is the table column order for User lists.
var UserColumns = []string{"id", "name", "role", "user_groups", "notify_by"}

// UserFrom converts a user record. withEmail adds the email address.
func UserFrom(r record, withEmail bool) User {
	u := User{
		ID: str(r["user_id"]), Name: str(r["display_name"]), Role: UserRoleName(toIntDefault(r["user_role"], -1)),
		UserGroups: strs(r["user_groups"]), NotifyBy: []string{},
	}
	if u.UserGroups == nil {
		u.UserGroups = []string{}
	}
	for _, x := range anyList(r["notify_medium"]) {
		if f, ok := x.(float64); ok {
			u.NotifyBy = append(u.NotifyBy, AlertMediumName(int(f)))
		}
	}
	u.IsContact, _ = r["is_contact"].(bool)
	u.Invited, _ = r["is_invited"].(bool)
	if withEmail {
		u.Email = str(r["email_address"])
	}
	return u
}

// UserGroup is the compact form of a user group.
type UserGroup struct {
	ID               string   `json:"id" yaml:"id"`
	Name             string   `json:"name" yaml:"name"`
	Product          string   `json:"product" yaml:"product"`
	UserIDs          []string `json:"user_ids" yaml:"user_ids"`
	UserCount        int      `json:"user_count" yaml:"user_count"`
	AttributeGroupID string   `json:"attribute_group_id,omitempty" yaml:"attribute_group_id,omitempty"`
}

// UserGroupColumns is the table column order for UserGroup lists.
var UserGroupColumns = []string{"id", "name", "product", "user_count"}

// UserGroupFrom converts a user group record.
func UserGroupFrom(r record) UserGroup {
	ids := strs(r["users"])
	if ids == nil {
		ids = []string{}
	}
	return UserGroup{
		ID: str(r["user_group_id"]), Name: str(r["display_name"]), Product: ProductName(toInt(r["product_id"])),
		UserIDs: ids, UserCount: len(ids), AttributeGroupID: str(r["attribute_group_id"]),
	}
}
