package handlers

import (
	"errors"
	"go-hexagonal-architecture/core/domains"
	"go-hexagonal-architecture/core/models"
	services "go-hexagonal-architecture/core/ports/services"
	"log"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt"
	"github.com/spf13/viper"
)

type UserInsuranceHandler struct {
	UserInsuranceSrv services.UserInsuranceService
}

func NewUserInsuranceHandler(insSrv services.UserInsuranceService) *UserInsuranceHandler {
	return &UserInsuranceHandler{UserInsuranceSrv: insSrv}
}

func (h *UserInsuranceHandler) LoginDBHandler(c *fiber.Ctx) error {
	var loginData models.LoginResp
	if err := c.BodyParser(&loginData); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "ข้อมูลไม่ถูกต้อง",
		})
	}

	token, err := h.UserInsuranceSrv.SignIncookie(loginData)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	c.Cookie(&fiber.Cookie{
		Name:     "Car_Insurance",
		Value:    token,
		Expires:  time.Now().Add(time.Hour * 24),
		HTTPOnly: true,
		// SameSite: "Lax",
		Secure:   false,
		SameSite: "none",
		Path:     "/",
	})

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"Login": "เข้าสู่ระบบสำเร็จ",
	})
}

func (h *UserInsuranceHandler) LogoutDBHandler(c *fiber.Ctx) error {
	c.Cookie(&fiber.Cookie{
		Name:     "Car_Insurance",
		Value:    "",
		Expires:  time.Now().Add(-time.Hour),
		HTTPOnly: true,
		Secure:   false,
		SameSite: "none",
		Path:     "/",
	})

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"Logout": "ออกจากระบบสำเร็จ",
	})
}

func (h *UserInsuranceHandler) GetProfileCookie(c *fiber.Ctx) error {
	cookie := c.Cookies("Car_Insurance")

	if cookie == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized access",
		})
	}

	token, err := jwt.Parse(cookie, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid token")
		}
		return []byte(viper.GetString("token.secret_key")), nil
	})
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid token",
		})
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID := claims["user_id"].(string)

		result, err := h.UserInsuranceSrv.GetProfileByCookieId(userID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"status": "error",
				"error":  err.Error(),
			})
		}

		return c.JSON(fiber.Map{
			"status": "success",
			"result": result,
		})
	}

	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": "Unauthorized access",
	})
}

func (h *UserInsuranceHandler) CreateUserHandler(c *fiber.Ctx) error {
	var req models.UserResp

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "Invalid request payload",
		})
	}

	if h.UserInsuranceSrv == nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Service is not available",
		})
	}

	err := h.UserInsuranceSrv.CreateUserService(req)
	if err != nil {
		log.Println("Error creating  User:", err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "Failed to create  User",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": "User  created successfully",
	})
}

func (h *UserInsuranceHandler) GetAllUserHandler(c *fiber.Ctx) error {
	insuranceCompanies, err := h.UserInsuranceSrv.GetAllUserSevice()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Failed to user insurance",
		})
	}

	return c.Status(fiber.StatusOK).JSON(insuranceCompanies)
}

func (h *UserInsuranceHandler) CheckAuth(c *fiber.Ctx) error {
	cookie := c.Cookies("Car_Insurance")
	if cookie == "" {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Unauthorized access",
		})
	}

	token, err := jwt.Parse(cookie, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("invalid token")
		}
		return []byte(viper.GetString("token.secret_key")), nil
	})

	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "Invalid token",
		})
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		userID := claims["user_id"]
		c.Locals("user_id", userID)
		return c.Next()
	}

	return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
		"error": "Unauthorized access",
	})
}

func (h *UserInsuranceHandler) UpdateUserHandler(c *fiber.Ctx) error {
	userID := c.Params("user_id")

	var updatedQuestion domains.User
	if err := c.BodyParser(&updatedQuestion); err != nil {
		return c.Status(http.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request payload"})
	}

	updates := map[string]interface{}{}

	if updatedQuestion.Firstname != "" {
		updates["firstname"] = updatedQuestion.Firstname
	}
	if updatedQuestion.Lastname != "" {
		updates["lastname"] = updatedQuestion.Lastname
	}
	if updatedQuestion.Username != "" {
		updates["username"] = updatedQuestion.Username
	}
	if updatedQuestion.Email != "" {
		updates["email"] = updatedQuestion.Email
	}
	if updatedQuestion.Password != "" {
		updates["password"] = updatedQuestion.Password
	}
	if updatedQuestion.Status != "" {
		updates["status"] = updatedQuestion.Status
	}

	err := h.UserInsuranceSrv.UpdateUserWithMapService(userID, updates)
	if err != nil {
		return c.Status(http.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	return c.Status(http.StatusOK).JSON(fiber.Map{"message": "User updated successfully"})
}
