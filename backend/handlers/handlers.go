package handlers

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/cloudinary/cloudinary-go/v2"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"github.com/vishal567vicky-ctrl/staynest-booking/config"
	"github.com/vishal567vicky-ctrl/staynest-booking/middleware"
	"github.com/vishal567vicky-ctrl/staynest-booking/models"
	"github.com/vishal567vicky-ctrl/staynest-booking/services"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func RespondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func logAudit(actor, action, resource string) {
	_, _ = config.GetCollection("audit_logs").InsertOne(context.Background(), models.AuditLog{
		ID:        primitive.NewObjectID(),
		Actor:     actor,
		Action:    action,
		Resource:  resource,
		CreatedAt: time.Now(),
	})
}

func Register(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Email == "" {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid registration payload"})
		return
	}
	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	b := make([]byte, 2)
	_, _ = rand.Read(b)
	user := models.User{
		ID:        primitive.NewObjectID(),
		UserCode:  fmt.Sprintf("GUEST%s", hex.EncodeToString(b)),
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(hash),
		Role:      "guest",
		CreatedAt: time.Now(),
	}
	_, err := config.GetCollection("users").InsertOne(r.Context(), user)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to register user"})
		return
	}
	RespondJSON(w, 201, map[string]interface{}{"success": true, "data": user})
}

func Login(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid request"})
		return
	}
	var user models.User
	err := config.GetCollection("users").FindOne(r.Context(), bson.M{"email": req.Email}).Decode(&user)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		RespondJSON(w, 401, map[string]interface{}{"success": false, "error": "Invalid credentials"})
		return
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"id":    user.ID.Hex(),
		"email": user.Email,
		"role":  user.Role,
		"exp":   time.Now().Add(24 * time.Hour).Unix(),
	})
	signed, _ := token.SignedString([]byte(config.AppConfig.JWTSecret))
	RespondJSON(w, 200, map[string]interface{}{"success": true, "token": signed, "user": user})
}

func ListProperties(w http.ResponseWriter, r *http.Request) {
	filterVal := r.URL.Query().Get("city")
	if cached, ok := services.GetCachedProperties(r.Context(), filterVal, 1); ok {
		RespondJSON(w, 200, map[string]interface{}{"success": true, "data": cached})
		return
	}
	cursor, err := config.GetCollection("properties").Find(r.Context(), bson.M{})
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Database error"})
		return
	}
	defer cursor.Close(r.Context())
	var all []models.Property
	_ = cursor.All(r.Context(), &all)
	result := make([]models.Property, 0)
	for _, item := range all {
		if filterVal == "" || filterVal == "All" || item.City == filterVal {
			result = append(result, item)
		}
	}
	services.SetCachedProperties(r.Context(), filterVal, 1, result)
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": result})
}

func CreateProperty(w http.ResponseWriter, r *http.Request) {
	var item models.Property
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid payload"})
		return
	}
	item.ID = primitive.NewObjectID()
	item.Status = "active"
	item.CreatedAt = time.Now()
	item.UpdatedAt = time.Now()
	_, err := config.GetCollection("properties").InsertOne(r.Context(), item)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to create"})
		return
	}
	logAudit("admin", "create", "property")
	RespondJSON(w, 201, map[string]interface{}{"success": true, "data": item})
}

// Bug #22: Admin date edit persists raw string instead of parsing into time.Time.
func UpdateProperty(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid ID"})
		return
	}
	var update map[string]interface{}
	_ = json.NewDecoder(r.Body).Decode(&update)
	delete(update, "_id")
	update["updatedAt"] = time.Now()
	_, _ = config.GetCollection("properties").UpdateOne(r.Context(), bson.M{"_id": id}, bson.M{"$set": update})
	logAudit("admin", "update", "property")
	RespondJSON(w, 200, map[string]interface{}{"success": true})
}

func DeleteProperty(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid ID"})
		return
	}
	_, _ = config.GetCollection("properties").UpdateOne(r.Context(), bson.M{"_id": id}, bson.M{"$set": bson.M{"isDeleted": true}})
	logAudit("admin", "delete", "property")
	RespondJSON(w, 200, map[string]interface{}{"success": true})
}

func CreateBooking(w http.ResponseWriter, r *http.Request) {
	var rec models.Booking
	if err := json.NewDecoder(r.Body).Decode(&rec); err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid request"})
		return
	}
	userIDHex, _ := r.Context().Value(middleware.UserIDKey).(string)
	uid, _ := primitive.ObjectIDFromHex(userIDHex)
	rec.ID = primitive.NewObjectID()
	rec.UserID = uid
	rec.Status = "pending"
	rec.CreatedAt = time.Now()
	_, err := config.GetCollection("bookings").InsertOne(r.Context(), rec)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to save"})
		return
	}
	_ = services.RecordTrendingScore(r.Context(), rec.TargetID.Hex(), float64(rec.Quantity))
	RespondJSON(w, 201, map[string]interface{}{"success": true, "data": rec})
}

func ListBookings(w http.ResponseWriter, r *http.Request) {
	cursor, err := config.GetCollection("bookings").Find(r.Context(), bson.M{})
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to load records"})
		return
	}
	defer cursor.Close(r.Context())
	var rows []models.Booking
	_ = cursor.All(r.Context(), &rows)
	if rows == nil {
		rows = []models.Booking{}
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": rows})
}

func UpdateBookingStatus(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid ID"})
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	_ = json.NewDecoder(r.Body).Decode(&body)
	// Bug #25: No state transition guard (cancelled/rejected/completed can be overwritten).
	_, _ = config.GetCollection("bookings").UpdateOne(r.Context(), bson.M{"_id": id}, bson.M{"$set": bson.M{"status": body.Status}})
	logAudit("admin", "status_update", "booking")
	RespondJSON(w, 200, map[string]interface{}{"success": true})
}

func ListAdminUsers(w http.ResponseWriter, r *http.Request) {
	cursor, err := config.GetCollection("users").Find(r.Context(), bson.M{})
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to load users"})
		return
	}
	defer cursor.Close(r.Context())
	var users []models.User
	_ = cursor.All(r.Context(), &users)
	if users == nil {
		users = []models.User{}
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": users})
}

func ResetUserPassword(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid user ID"})
		return
	}
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	rawPassword := hex.EncodeToString(b)
	hash, _ := bcrypt.GenerateFromPassword([]byte(rawPassword), 10)
	_, _ = config.GetCollection("users").UpdateOne(r.Context(), bson.M{"_id": id}, bson.M{"$set": bson.M{"password": string(hash)}})
	logAudit("admin", "reset_password", "user")
	RespondJSON(w, 200, map[string]interface{}{"success": true, "newPassword": rawPassword})
}

func CreateAdminUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	hash, _ := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	user := models.User{
		ID:        primitive.NewObjectID(),
		UserCode:  "ADM001",
		Name:      req.Name,
		Email:     req.Email,
		Password:  string(hash),
		Role:      req.Role,
		CreatedAt: time.Now(),
	}
	_, _ = config.GetCollection("users").InsertOne(r.Context(), user)
	logAudit("super_admin", "create_admin", "user")
	RespondJSON(w, 201, map[string]interface{}{"success": true, "data": user})
}

func DeleteAdminUser(w http.ResponseWriter, r *http.Request) {
	id, err := primitive.ObjectIDFromHex(chi.URLParam(r, "id"))
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "Invalid ID"})
		return
	}
	_, _ = config.GetCollection("users").DeleteOne(r.Context(), bson.M{"_id": id})
	logAudit("super_admin", "delete_admin", "user")
	RespondJSON(w, 200, map[string]interface{}{"success": true})
}

// Bug #27: Audit log pagination skips (page-1)*(limit-1), repeating boundary rows across pages.
func GetAuditLogs(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit < 2 {
		limit = 10
	}
	coll := config.GetCollection("audit_logs")
	total, _ := coll.CountDocuments(r.Context(), bson.M{})
	skip := int64((page - 1) * (limit - 1))
	cursor, err := coll.Find(r.Context(), bson.M{}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetSkip(skip).SetLimit(int64(limit)))
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": "Failed to fetch audit logs"})
		return
	}
	defer cursor.Close(r.Context())
	var logs []models.AuditLog
	_ = cursor.All(r.Context(), &logs)
	if logs == nil {
		logs = []models.AuditLog{}
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "data": logs, "total": total, "page": page, "limit": limit})
}

func UploadImage(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseMultipartForm(10 << 20)
	file, _, err := r.FormFile("image")
	if err != nil {
		RespondJSON(w, 400, map[string]interface{}{"success": false, "error": "No file uploaded"})
		return
	}
	defer file.Close()
	cld, err := cloudinary.NewFromParams(
		config.AppConfig.CloudinaryName,
		config.AppConfig.CloudinaryKey,
		config.AppConfig.CloudinarySecret,
	)
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	res, err := cld.Upload.Upload(ctx, file, uploader.UploadParams{Folder: "staynest-booking"})
	if err != nil {
		RespondJSON(w, 500, map[string]interface{}{"success": false, "error": err.Error()})
		return
	}
	RespondJSON(w, 200, map[string]interface{}{"success": true, "url": res.SecureURL})
}
