package handlers

import (
	"net/http"
	"notes_app/database"
	"notes_app/models"
	"notes_app/utils"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Name      string `json:"name"`
	Email     string `json:"email" binding:"required,email"`
	Password  string `json:"password" binding:"required,min=6"`
}

type LoginInput struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=6"`
}

func Register(c *gin.Context) {
	var input RegisterInput
	if err := c.BindJSON(&input); err != nil {
		return
	}
	first := input.FirstName
	last := input.LastName
	if first == "" && last == "" {
		if input.Name != "" {
			parts := strings.Fields(input.Name)
			if len(parts) == 1 {
				first = parts[0]
				last = ""
			} else if len(parts) >= 1 {
				first = strings.Join(parts[:len(parts)-1], " ")
				last = parts[len(parts)-1]
			}
		} else {
			c.JSON(http.StatusBadRequest, gin.H{"error": "first_name/last_name or name is required"})
			return
		}
	}
	var existingUser models.User
	if err := database.DB.Where("email = ?", input.Email).First(&existingUser).Error; err == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Email already registered"})
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to hash password"})
		return
	}

	user := models.User{
		FirstName: first,
		LastName:  last,
		Name:      strings.TrimSpace(first + " " + last),
		Email:     input.Email,
		Password:  string(hash),
	}
	if err := database.DB.Create(&user).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create user / or email alreaady registered"})
		return
	}
	token, _ := utils.GenerateToken(user.ID)

	userResponse := models.DetailedUserResponse{
		ID:            user.ID,
		Email:         user.Email,
		FirstName:     user.FirstName,
		LastName:      user.LastName,
		CreatedAt:     user.CreatedAt.Format(time.RFC3339),
		EmailVerified: false,
	}
	response := models.SuccessResponse{}
	response.Success.Status = http.StatusCreated
	response.Success.Message = "User registered successfully"
	response.Success.Data = models.AuthData{
		User:  userResponse,
		Token: token,
	}
	c.JSON(http.StatusCreated, response)
}

func Login(c *gin.Context) {
	var input LoginInput
	if err := c.BindJSON(&input); err != nil {
		return
	}
	var user models.User
	if err := database.DB.Where("email = ?", input.Email).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid email or password"})
		return
	}
	token, _ := utils.GenerateToken(user.ID)

	userResponse := models.DetailedUserResponse{
		ID:            user.ID,
		Email:         user.Email,
		FirstName:     user.FirstName,
		LastName:      user.LastName,
		CreatedAt:     user.CreatedAt.Format(time.RFC3339),
		EmailVerified: false,
	}
	response := models.SuccessResponse{}
	response.Success.Status = http.StatusOK
	response.Success.Message = "User logged in successfully"
	response.Success.Data = models.AuthData{
		User:  userResponse,
		Token: token,
	}
	c.JSON(http.StatusOK, response)
}

func ChangePassword(c *gin.Context) {
	var input ChangePasswordRequest
	if err := c.BindJSON(&input); err != nil {
		// c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})s
		return
	}

	// get user id from context (set by middleware)
	uid, exists := c.Get("userID")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	userID, ok := uid.(uint)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid user id in token"})
		return
	}

	var user models.User
	if err := database.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}

	// verify current password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.CurrentPassword)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "current password is incorrect"})
		return
	}

	// hash new password
	newHashed, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash new password"})
		return
	}

	if err := database.DB.Model(&user).Update("password_hash", string(newHashed)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to update password"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "password updated"})
}

func ForgotPassword(c *gin.Context) {
	var body struct {
		Email string `json:"email" binding:"required,email"`
	}
	if err := c.BindJSON(&body); err != nil {
		return
	}

	var user models.User
	if err := database.DB.Where("email = ?", body.Email).First(&user).Error; err != nil {
		// To prevent email enumeration, respond with success even if user not found
		c.JSON(http.StatusOK, gin.H{"message": "if the email exists, a reset link has been sent"})
		return
	}

	resetToken := utils.GenerateRandomToken(32)
	expiration := time.Now().Add(1 * time.Hour)

	user.ResetToken = resetToken
	user.ResetExpiry = expiration
	database.DB.Save(&user)

	c.JSON(http.StatusOK, gin.H{
		"message":     " Password reset link has been sent",
		"reset_token": resetToken,
		"expires_at":  expiration.Format(time.RFC3339),
	})
}

func ResetPassword(c *gin.Context) {
	var input struct {
		Token       string `json:"token"`
		NewPassword string `json:"new_password"`
	}
	if err := c.BindJSON(&input); err != nil {
		return
	}

	var user models.User
	if err := database.DB.Where("reset_token = ?", input.Token).First(&user).Error; err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid or expired reset token"})
		return
	}

	if time.Now().After(user.ResetExpiry) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "reset token has expired"})
		return
	}

	newHashed, err := bcrypt.GenerateFromPassword([]byte(input.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to hash new password"})
		return
	}

	user.Password = string(newHashed)
	user.ResetToken = ""
	database.DB.Save(&user)

	c.JSON(http.StatusOK, gin.H{"message": "password has been reset"})
}
