
package middleware

import (
    "fmt"

    "github.com/gin-gonic/gin"
    "github.com/google/uuid"
)

func GetUserID(c *gin.Context) (uuid.UUID, error) {
    value, exists := c.Get(ContextUserID)

    if !exists {
        return uuid.Nil, fmt.Errorf("user ID not found in context")
    }

    userID, ok := value.(string)
    if !ok {
        return uuid.Nil, fmt.Errorf("invalid user ID in context")
    }

    id, err := uuid.Parse(userID)
    if err != nil {
        return uuid.Nil, fmt.Errorf("invalid user ID: %w", err)
    }

    return id, nil
}

func GetUserRole(c *gin.Context) (string, error) {
    value, exists := c.Get(ContextRole)

    if !exists {
        return "", fmt.Errorf("user role not found in context")
    }

    role, ok := value.(string)
    if !ok {
        return "", fmt.Errorf("invalid user role in context")
    }

    return role, nil
}
