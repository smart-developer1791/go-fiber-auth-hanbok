package main

import (
	"log"
	"os"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/glebarez/sqlite"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/session"
	"github.com/gofiber/template/html/v2"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type User struct {
	ID        uint      `gorm:"primaryKey"`
	Email     string    `gorm:"uniqueIndex;size:255"`
	Phone     string    `gorm:"size:20"`
	Password  string    `gorm:"size:255"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type AuthResponse struct {
	Success bool              `json:"success"`
	Message string            `json:"message"`
	Errors  []ValidationError `json:"errors,omitempty"`
}

var (
	db    *gorm.DB
	store *session.Store
)

func main() {
	initDatabase()

	engine := html.New("./templates", ".html")
	engine.Reload(true)

	app := fiber.New(fiber.Config{
		Views:       engine,
		ViewsLayout: "",
	})

	store = session.New(session.Config{
		Expiration:     24 * time.Hour,
		CookieHTTPOnly: true,
		CookieSecure:   false,
		CookieSameSite: "Lax",
	})

	app.Use(logger.New())

	app.Get("/", func(c *fiber.Ctx) error {
		sess, _ := store.Get(c)
		if sess.Get("user_id") != nil {
			return c.Redirect("/dashboard")
		}
		return c.Redirect("/login")
	})

	app.Get("/login", func(c *fiber.Ctx) error {
		sess, _ := store.Get(c)
		if sess.Get("user_id") != nil {
			return c.Redirect("/dashboard")
		}
		return c.Render("login", fiber.Map{})
	})

	app.Get("/register", func(c *fiber.Ctx) error {
		sess, _ := store.Get(c)
		if sess.Get("user_id") != nil {
			return c.Redirect("/dashboard")
		}
		return c.Render("register", fiber.Map{})
	})

	app.Get("/dashboard", func(c *fiber.Ctx) error {
		sess, _ := store.Get(c)
		userID := sess.Get("user_id")
		if userID == nil {
			return c.Redirect("/login")
		}

		var user User
		if err := db.First(&user, userID).Error; err != nil {
			sess.Destroy()
			return c.Redirect("/login")
		}

		return c.Render("dashboard", fiber.Map{
			"Email": user.Email,
		})
	})

	app.Post("/api/login", handleLogin)
	app.Post("/api/register", handleRegister)
	app.Post("/api/validate", handleValidation)
	app.Post("/logout", handleLogout)

	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Hanbok Auth Server running on port %s", port)
	log.Fatal(app.Listen(":" + port))
}

func initDatabase() {
	var err error
	db, err = gorm.Open(sqlite.Open("auth.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect database:", err)
	}

	db.AutoMigrate(&User{})

	var count int64
	db.Model(&User{}).Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("demo123456"), bcrypt.DefaultCost)
		demoUser := User{
			Email:    "demo@hanbok.kr",
			Phone:    "+1 (555) 123-4567",
			Password: string(hashedPassword),
		}
		db.Create(&demoUser)
		log.Println("Demo user created: demo@hanbok.kr / demo123456")
	}
}

func handleLogin(c *fiber.Ctx) error {
	type LoginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Invalid request format",
		})
	}

	errors := validateLoginFields(req.Email, req.Password)
	if len(errors) > 0 {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Validation failed",
			Errors:  errors,
		})
	}

	var user User
	if err := db.Where("email = ?", strings.ToLower(strings.TrimSpace(req.Email))).First(&user).Error; err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Invalid credentials",
			Errors: []ValidationError{
				{Field: "email", Message: "Account not found with this email"},
			},
		})
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Invalid credentials",
			Errors: []ValidationError{
				{Field: "password", Message: "Incorrect password"},
			},
		})
	}

	sess, _ := store.Get(c)
	sess.Set("user_id", user.ID)
	sess.Save()

	return c.JSON(AuthResponse{
		Success: true,
		Message: "Welcome back!",
	})
}

func handleRegister(c *fiber.Ctx) error {
	type RegisterRequest struct {
		Email           string `json:"email"`
		Password        string `json:"password"`
		ConfirmPassword string `json:"confirmPassword"`
	}

	var req RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Invalid request format",
		})
	}

	errors := validateRegisterFields(req.Email, req.Password, req.ConfirmPassword)
	if len(errors) > 0 {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Validation failed",
			Errors:  errors,
		})
	}

	email := strings.ToLower(strings.TrimSpace(req.Email))

	var existingUser User
	if err := db.Where("email = ?", email).First(&existingUser).Error; err == nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Registration failed",
			Errors: []ValidationError{
				{Field: "email", Message: "This email is already registered"},
			},
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Server error occurred",
		})
	}

	user := User{
		Email:    email,
		Password: string(hashedPassword),
	}

	if err := db.Create(&user).Error; err != nil {
		return c.JSON(AuthResponse{
			Success: false,
			Message: "Failed to create account",
		})
	}

	sess, _ := store.Get(c)
	sess.Set("user_id", user.ID)
	sess.Save()

	return c.JSON(AuthResponse{
		Success: true,
		Message: "Account created successfully!",
	})
}

func handleValidation(c *fiber.Ctx) error {
	type ValidateRequest struct {
		Field string `json:"field"`
		Value string `json:"value"`
		Extra string `json:"extra"`
	}

	var req ValidateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.JSON(fiber.Map{"valid": false, "message": "Invalid request"})
	}

	switch req.Field {
	case "email":
		return validateEmailField(c, req.Value)
	case "password":
		return validatePasswordField(c, req.Value)
	case "confirmPassword":
		return validateConfirmPasswordField(c, req.Value, req.Extra)
	default:
		return c.JSON(fiber.Map{"valid": true})
	}
}

func validateEmailField(c *fiber.Ctx, email string) error {
	email = strings.TrimSpace(email)

	if email == "" {
		return c.JSON(fiber.Map{"valid": false, "message": "Email is required"})
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(email) {
		return c.JSON(fiber.Map{"valid": false, "message": "Please enter a valid email address"})
	}

	if len(email) > 255 {
		return c.JSON(fiber.Map{"valid": false, "message": "Email is too long (max 255 characters)"})
	}

	return c.JSON(fiber.Map{"valid": true, "message": "Email looks good"})
}

func validatePasswordField(c *fiber.Ctx, password string) error {
	if password == "" {
		return c.JSON(fiber.Map{"valid": false, "message": "Password is required", "strength": 0})
	}

	strength := calculatePasswordStrength(password)

	if len(password) < 8 {
		return c.JSON(fiber.Map{
			"valid":    false,
			"message":  "Password must be at least 8 characters",
			"strength": strength,
		})
	}

	if len(password) > 128 {
		return c.JSON(fiber.Map{
			"valid":    false,
			"message":  "Password is too long (max 128 characters)",
			"strength": strength,
		})
	}

	var strengthMsg string
	switch {
	case strength >= 80:
		strengthMsg = "Excellent password strength"
	case strength >= 60:
		strengthMsg = "Good password strength"
	case strength >= 40:
		strengthMsg = "Moderate password strength"
	default:
		strengthMsg = "Consider adding numbers or symbols"
	}

	return c.JSON(fiber.Map{
		"valid":    true,
		"message":  strengthMsg,
		"strength": strength,
	})
}

func validateConfirmPasswordField(c *fiber.Ctx, confirm, password string) error {
	if confirm == "" {
		return c.JSON(fiber.Map{"valid": false, "message": "Please confirm your password"})
	}

	if confirm != password {
		return c.JSON(fiber.Map{"valid": false, "message": "Passwords do not match"})
	}

	return c.JSON(fiber.Map{"valid": true, "message": "Passwords match"})
}

func calculatePasswordStrength(password string) int {
	strength := 0

	if len(password) >= 8 {
		strength += 25
	}
	if len(password) >= 12 {
		strength += 15
	}
	if len(password) >= 16 {
		strength += 10
	}

	var hasLower, hasUpper, hasDigit, hasSpecial bool
	for _, char := range password {
		switch {
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsDigit(char):
			hasDigit = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if hasLower {
		strength += 10
	}
	if hasUpper {
		strength += 15
	}
	if hasDigit {
		strength += 15
	}
	if hasSpecial {
		strength += 20
	}

	if strength > 100 {
		strength = 100
	}

	return strength
}

func validateLoginFields(email, password string) []ValidationError {
	var errors []ValidationError

	email = strings.TrimSpace(email)
	if email == "" {
		errors = append(errors, ValidationError{Field: "email", Message: "Email is required"})
	} else {
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
		if !emailRegex.MatchString(email) {
			errors = append(errors, ValidationError{Field: "email", Message: "Please enter a valid email"})
		}
	}

	if password == "" {
		errors = append(errors, ValidationError{Field: "password", Message: "Password is required"})
	}

	return errors
}

func validateRegisterFields(email, password, confirmPassword string) []ValidationError {
	var errors []ValidationError

	email = strings.TrimSpace(email)
	if email == "" {
		errors = append(errors, ValidationError{Field: "email", Message: "Email is required"})
	} else {
		emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
		if !emailRegex.MatchString(email) {
			errors = append(errors, ValidationError{Field: "email", Message: "Please enter a valid email"})
		}
	}

	if password == "" {
		errors = append(errors, ValidationError{Field: "password", Message: "Password is required"})
	} else if len(password) < 8 {
		errors = append(errors, ValidationError{Field: "password", Message: "Password must be at least 8 characters"})
	}

	if confirmPassword == "" {
		errors = append(errors, ValidationError{Field: "confirmPassword", Message: "Please confirm your password"})
	} else if confirmPassword != password {
		errors = append(errors, ValidationError{Field: "confirmPassword", Message: "Passwords do not match"})
	}

	return errors
}

func handleLogout(c *fiber.Ctx) error {
	sess, _ := store.Get(c)
	sess.Destroy()
	return c.Redirect("/login")
}
