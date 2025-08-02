package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/onsi/ginkgo/v2"
	"github.com/onsi/gomega"

	"ecommerce-backend/controllers"
	"ecommerce-backend/database"
	"ecommerce-backend/middleware"
	"ecommerce-backend/models"
)

var _ = ginkgo.Describe("E-commerce API", func() {
	var router *gin.Engine
	var token string

	ginkgo.BeforeEach(func() {
		// Initialize test database
		database.InitDB()
		
		// Setup router
		gin.SetMode(gin.TestMode)
		router = gin.New()
		
		// Public routes
		router.POST("/users", controllers.CreateUser)
		router.POST("/users/login", controllers.LoginUser)
		router.GET("/users", controllers.GetUsers)
		router.POST("/items", controllers.CreateItem)
		router.GET("/items", controllers.GetItems)

		// Protected routes
		protected := router.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.POST("/carts", controllers.AddToCart)
			protected.GET("/carts", controllers.GetCarts)
			protected.POST("/orders", controllers.CreateOrder)
			protected.GET("/orders", controllers.GetOrders)
		}
	})

	ginkgo.Context("User Management", func() {
		ginkgo.It("should create a new user", func() {
			user := models.UserInput{
				Username: "testuser",
				Password: "password123",
			}
			jsonData, _ := json.Marshal(user)

			req, _ := http.NewRequest("POST", "/users", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			gomega.Expect(w.Code).To(gomega.Equal(http.StatusCreated))
		})

		ginkgo.It("should login user and return token", func() {
			// First create user
			user := models.User{Username: "testuser", Password: "password123"}
			database.DB.Create(&user)

			loginData := models.LoginInput{
				Username: "testuser",
				Password: "password123",
			}
			jsonData, _ := json.Marshal(loginData)

			req, _ := http.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			gomega.Expect(w.Code).To(gomega.Equal(http.StatusOK))

			var response models.LoginResponse
			json.Unmarshal(w.Body.Bytes(), &response)
			token = response.Token
			gomega.Expect(token).ToNot(gomega.BeEmpty())
		})
	})

	ginkgo.Context("Item Management", func() {
		ginkgo.It("should create an item", func() {
			item := models.ItemInput{
				Name:        "Test Item",
				Price:       99.99,
				Description: "Test Description",
			}
			jsonData, _ := json.Marshal(item)

			req, _ := http.NewRequest("POST", "/items", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			gomega.Expect(w.Code).To(gomega.Equal(http.StatusCreated))
		})

		ginkgo.It("should get all items", func() {
			req, _ := http.NewRequest("GET", "/items", nil)
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			gomega.Expect(w.Code).To(gomega.Equal(http.StatusOK))
		})
	})

	ginkgo.Context("Cart Management", func() {
		ginkgo.BeforeEach(func() {
			// Create user and get token
			user := models.User{Username: "cartuser", Password: "password123"}
			database.DB.Create(&user)

			loginData := models.LoginInput{Username: "cartuser", Password: "password123"}
			jsonData, _ := json.Marshal(loginData)

			req, _ := http.NewRequest("POST", "/users/login", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			var response models.LoginResponse
			json.Unmarshal(w.Body.Bytes(), &response)
			token = response.Token

			// Create test item
			item := models.Item{Name: "Test Item", Price: 99.99}
			database.DB.Create(&item)
		})

		ginkgo.It("should add item to cart", func() {
			cartData := models.AddToCartInput{ItemID: 1, Quantity: 2}
			jsonData, _ := json.Marshal(cartData)

			req, _ := http.NewRequest("POST", "/carts", bytes.NewBuffer(jsonData))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			gomega.Expect(w.Code).To(gomega.Equal(http.StatusOK))
		})
	})
})

func TestEcommerceAPI(t *testing.T) {
	gomega.RegisterFailHandler(ginkgo.Fail)
	ginkgo.RunSpecs(t, "E-commerce API Suite")
}