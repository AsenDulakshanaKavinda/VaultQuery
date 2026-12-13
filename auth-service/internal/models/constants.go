package models

// User statuses
const (
    UserStatusPending  = "pending"
    UserStatusActive   = "active"
    UserStatusDisabled = "disabled"
)

// User roles
const (
    UserRoleEmployee = "employee"
    UserRoleAdmin    = "admin"
)

// Audit event types
const (
    EventUserRegistered       = "user.registered"
    EventUserLogin            = "user.login"
    EventUserLoginFailed      = "user.login_failed"
    EventUserLogout           = "user.logout"
    EventEmailVerified        = "user.email_verified"
    EventPasswordResetRequest = "user.password_reset_requested"
    EventPasswordReset        = "user.password_reset"
    EventTokenRefreshed       = "auth.token_refreshed"
    EventTokenRevoked         = "auth.token_revoked"
    EventAccountDisabled      = "user.account_disabled"
)