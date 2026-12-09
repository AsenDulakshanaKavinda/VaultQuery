
package middleware

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

// RequireRole checks whether the authenticated user
// has at least one of the required roles.
func RequireRole(allowedRoles ...string) gin.HandlerFunc {
    return func(c *gin.Context) {

        // Get role from authentication middleware.
        roleValue, exists := c.Get(ContextRole)

        if !exists {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "error": "Authentication required",
            })
            return
        }

        userRole, ok := roleValue.(string)

        if !ok {
            c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
                "error": "Invalid authentication context",
            })
            return
        }

        // Check whether user's role is allowed.
        for _, allowedRole := range allowedRoles {
            if userRole == allowedRole {
                c.Next()
                return
            }
        }

        // Authenticated but insufficient permissions.
        c.AbortWithStatusJSON(http.StatusForbidden, gin.H{
            "error": "You do not have permission to access this resource",
        })
    }
}
