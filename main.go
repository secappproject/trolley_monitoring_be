package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func mustGetEnv(key string) string {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		log.Fatalf("❌ Missing required environment variable: %s", key)
	}
	return value
}

var db *sql.DB

type User struct {
	ID          int            `json:"id"`
	Username    string         `json:"username"`
	Password    string         `json:"-"`
	Role        string         `json:"role"`
	CompanyName sql.NullString `json:"companyName"`
	VendorType  sql.NullString `json:"vendorType"`
}

type UserRequest struct {
	Username    string         `json:"username" binding:"required"`
	Password    string         `json:"password,omitempty"`
	Role        string         `json:"role" binding:"required"`
	CompanyName sql.NullString `json:"companyName"`
	VendorType  sql.NullString `json:"vendorType"`
}

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type Vendor struct {
	ID          int       `json:"id"`
	CompanyName string    `json:"companyName" binding:"required"`
	VendorType  string    `json:"vendorType" binding:"required"`
	CreatedAt   time.Time `json:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

type Material struct {
	ID                  int    `json:"id"`
	MaterialCode        string `json:"material"`
	MaterialDescription string `json:"materialDescription"`
	ProductType         string `json:"productType"`
	CurrentQuantity     int    `json:"currentQuantity"`
	MaxBinQty           int    `json:"maxBinQty"`
	PackQuantity        int    `json:"packQuantity"`
	VendorStock         int    `json:"vendorStock"`
	Location            string `json:"lokasi"`
	VendorCode          string `json:"vendorCode"`
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found")
	}

	connStr := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		mustGetEnv("POSTGRES_HOST"), mustGetEnv("POSTGRES_USER"),
		mustGetEnv("POSTGRES_PASSWORD"), mustGetEnv("POSTGRES_DB"),
		mustGetEnv("POSTGRES_PORT"),
	)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("❌ DB Open Error:", err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("❌ DB Connection Error:", err)
	}

	router := gin.Default()

	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept", "Authorization", "X-User-Role", "X-User-Company"}
	router.Use(cors.New(config))

	api := router.Group("/api")
	{
		api.POST("/login", loginUser)

		users := api.Group("/users")
		users.Use(AuthMiddleware(), AdminOrSuperuserAuthMiddleware())
		{
			users.GET("/", getUsers)
			users.POST("/", SuperuserOnlyAuthMiddleware(), createUser)
			users.PUT("/:id", SuperuserOnlyAuthMiddleware(), updateUser)
			users.DELETE("/:id", SuperuserOnlyAuthMiddleware(), deleteUser)
		}

		vendors := api.Group("/vendors")
		vendors.Use(AuthMiddleware())
		{
			vendors.GET("/", getVendors)
			vendors.POST("/", SuperuserOnlyAuthMiddleware(), createVendor)
			vendors.PUT("/:id", SuperuserOnlyAuthMiddleware(), updateVendor)
			vendors.DELETE("/:id", SuperuserOnlyAuthMiddleware(), deleteVendor)
		}

		api.GET("/companies", AuthMiddleware(), getCompanies)
		api.GET("/vendor-types", AuthMiddleware(), getVendorTypes)

		materials := api.Group("/materials")
		materials.Use(AuthMiddleware())
		{
			materials.GET("/", getMaterials)
			materials.POST("/", SuperuserOnlyAuthMiddleware(), createMaterial)
			materials.PUT("/:id", SuperuserOnlyAuthMiddleware(), updateMaterial)
			materials.DELETE("/:id", SuperuserOnlyAuthMiddleware(), deleteMaterial)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8093"
	}
	router.Run(":" + port)
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetHeader("X-User-Role")
		if role == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
			return
		}
		c.Next()
	}
}

func SuperuserOnlyAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetHeader("X-User-Role") != "Superuser" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Superuser only"})
			return
		}
		c.Next()
	}
}

func AdminOrSuperuserAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetHeader("X-User-Role")
		if role != "Admin" && role != "Superuser" {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Admin/Superuser only"})
			return
		}
		c.Next()
	}
}

func loginUser(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	var user User
	err := db.QueryRow(
		"SELECT id, username, password, role, company_name, vendor_type FROM users WHERE username = $1",
		req.Username,
	).Scan(&user.ID, &user.Username, &user.Password, &user.Role, &user.CompanyName, &user.VendorType)

	if err != nil || user.Password != req.Password {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid credentials"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"username": user.Username,
		"role":     user.Role,
		"company":  user.CompanyName.String,
	})
}

func getUsers(c *gin.Context) {
	rows, _ := db.Query("SELECT id, username, role, company_name FROM users ORDER BY username")
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Username, &u.Role, &u.CompanyName)
		users = append(users, u)
	}
	c.JSON(http.StatusOK, users)
}

func createUser(c *gin.Context) {
	var req UserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var newUser User
	err := db.QueryRow(
		`INSERT INTO users (username, password, role, company_name, vendor_type)
         VALUES ($1, $2, $3, $4, $5)
         RETURNING id, username, role, company_name, vendor_type`,
		req.Username, req.Password, req.Role, req.CompanyName, req.VendorType,
	).Scan(&newUser.ID, &newUser.Username, &newUser.Role, &newUser.CompanyName, &newUser.VendorType)

	if err != nil {
		log.Printf("Error creating user: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat pengguna: " + err.Error()})
		return
	}

	c.JSON(http.StatusCreated, newUser)
}

func updateUser(c *gin.Context) {
	id := c.Param("id")
	var req UserRequest
	c.ShouldBindJSON(&req)
	_, err := db.Exec("UPDATE users SET username=$1, role=$2, company_name=$3 WHERE id=$4",
		req.Username, req.Role, req.CompanyName, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "User updated"})
}

func deleteUser(c *gin.Context) {
	db.Exec("DELETE FROM users WHERE id = $1", c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}

func getVendors(c *gin.Context) {
	rows, _ := db.Query("SELECT id, company_name, vendor_type FROM vendors")
	defer rows.Close()
	vendors := []Vendor{}
	for rows.Next() {
		var v Vendor
		rows.Scan(&v.ID, &v.CompanyName, &v.VendorType)
		vendors = append(vendors, v)
	}
	c.JSON(http.StatusOK, vendors)
}

func createVendor(c *gin.Context) {
	var v Vendor
	c.ShouldBindJSON(&v)
	db.QueryRow("INSERT INTO vendors (company_name, vendor_type) VALUES ($1, $2) RETURNING id",
		v.CompanyName, v.VendorType).Scan(&v.ID)
	c.JSON(http.StatusCreated, v)
}

func updateVendor(c *gin.Context) {
	id := c.Param("id")
	var v Vendor
	c.ShouldBindJSON(&v)
	db.Exec("UPDATE vendors SET company_name=$1, vendor_type=$2 WHERE id=$3", v.CompanyName, v.VendorType, id)
	c.JSON(http.StatusOK, gin.H{"message": "Vendor updated"})
}

func deleteVendor(c *gin.Context) {
	db.Exec("DELETE FROM vendors WHERE id = $1", c.Param("id"))
	c.JSON(http.StatusOK, gin.H{"message": "Vendor deleted"})
}

func getMaterials(c *gin.Context) {
	query := `SELECT id, material_code, material_description, product_type, 
	          current_quantity, max_bin_qty, pack_quantity, vendor_stock, 
	          COALESCE(location, ''), COALESCE(vendor_code, '') 
	          FROM materials ORDER BY material_code`

	rows, err := db.Query(query)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	materials := []Material{}
	for rows.Next() {
		var m Material
		rows.Scan(&m.ID, &m.MaterialCode, &m.MaterialDescription, &m.ProductType,
			&m.CurrentQuantity, &m.MaxBinQty, &m.PackQuantity, &m.VendorStock,
			&m.Location, &m.VendorCode)
		materials = append(materials, m)
	}
	c.JSON(http.StatusOK, materials)
}

func createMaterial(c *gin.Context) {
	var m Material
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := db.QueryRow(
		`INSERT INTO materials (material_code, material_description, product_type, 
		 current_quantity, max_bin_qty, pack_quantity, vendor_stock, location, vendor_code) 
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9) RETURNING id`,
		m.MaterialCode, m.MaterialDescription, m.ProductType,
		m.CurrentQuantity, m.MaxBinQty, m.PackQuantity, m.VendorStock, m.Location, m.VendorCode,
	).Scan(&m.ID)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal simpan material: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, m)
}

func updateMaterial(c *gin.Context) {
	id := c.Param("id")
	var m Material
	if err := c.ShouldBindJSON(&m); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	_, err := db.Exec(
		`UPDATE materials SET material_code=$1, material_description=$2, product_type=$3, 
		 current_quantity=$4, max_bin_qty=$5, pack_quantity=$6, vendor_stock=$7, 
		 location=$8, vendor_code=$9 WHERE id=$10`,
		m.MaterialCode, m.MaterialDescription, m.ProductType,
		m.CurrentQuantity, m.MaxBinQty, m.PackQuantity, m.VendorStock, m.Location, m.VendorCode, id,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Material updated"})
}

func deleteMaterial(c *gin.Context) {
	id := c.Param("id")
	_, err := db.Exec("DELETE FROM materials WHERE id = $1", id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal hapus data"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Material deleted"})
}

func getCompanies(c *gin.Context) {
	rows, _ := db.Query("SELECT company_name FROM vendors")
	defer rows.Close()
	list := []string{}
	for rows.Next() {
		var name string
		rows.Scan(&name)
		list = append(list, name)
	}
	c.JSON(http.StatusOK, list)
}

func getVendorTypes(c *gin.Context) {
	rows, _ := db.Query("SELECT DISTINCT vendor_type FROM vendors")
	defer rows.Close()
	list := []string{}
	for rows.Next() {
		var t string
		rows.Scan(&t)
		list = append(list, t)
	}
	c.JSON(http.StatusOK, list)
}
