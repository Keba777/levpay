package handlers

import (
    "github.com/levcode/levpay/user-service/internal/models"
    "github.com/levcode/levpay/user-service/internal/services"
    "net/http"

    "github.com/gin-gonic/gin"
    "gorm.io/gorm"
)

type UserHandler struct {
    UserService *services.UserService
}

func RegisterUserRoutes(r *gin.Engine, db *gorm.DB) {
    userService := services.NewUserService(db)
    h := &UserHandler{UserService: userService}
    userGroup := r.Group("/users")
    {
        userGroup.POST("/register", h.RegisterUser)
        // Add other routes here later
    }
}

// RegisterUser handles user registration
func (h *UserHandler) RegisterUser(c *gin.Context) {
    var input struct {
        Username string `json:"username" binding:"required"`
        Email    string `json:"email" binding:"required,email"`
        Password string `json:"password" binding:"required,min=6"`
    }

    if err := c.ShouldBindJSON(&input); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    hashedPassword := HashPassword(input.Password)

    user := &models.User{
        Username:     input.Username,
        Email:        input.Email,
        PasswordHash: hashedPassword,
    }

    err := h.UserService.CreateUser(user)
    if err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    // TODO: send verification email here

    c.JSON(http.StatusCreated, gin.H{
        "user_id": user.ID,
        "message": "User created. Verification email sent.",
    })
}
