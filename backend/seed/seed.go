package seed

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/mantrastra-567/staynest-booking/models"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"golang.org/x/crypto/bcrypt"
)

func ptrTime(t time.Time) *time.Time { return &t }

func defaultVariants(basePrice float64, cap int) []models.Variant {
	second := basePrice + 15
	if basePrice == 0 {
		second = 0
	}
	return []models.Variant{
		{ID: "std", Label: "Standard", Price: basePrice, Stock: cap},
		{ID: "pro", Label: "Plus / Priority", Price: second, Stock: cap},
	}
}

func defaultLessons(title string) []models.Lesson {
	return []models.Lesson{
		{ID: "l1", Title: "1. Introduction to " + title, Duration: "12 min", Summary: "Core concepts, setup, and real-world walkthrough."},
		{ID: "l2", Title: "2. Applied Lab & Edge Cases", Duration: "18 min", Summary: "Hands-on debugging, state transitions, and verification."},
		{ID: "l3", Title: "3. Production Checklist", Duration: "15 min", Summary: "Validation, caching, and final review."},
	}
}

func defaultQuiz(title string) []models.QuizQuestion {
	return []models.QuizQuestion{
		{Prompt: "Which HTTP status code indicates a malformed resource ID in " + title + "?", Options: []string{"200 OK", "400 Bad Request", "404 Not Found", "500 Internal Server Error"}, CorrectOption: 1},
		{Prompt: "What should happen when Redis is temporarily unavailable?", Options: []string{"Panic immediately", "Degrade gracefully to MongoDB", "Return empty JSON forever", "Disable authentication"}, CorrectOption: 1},
		{Prompt: "Where should server-side pricing and ownership checks run?", Options: []string{"Browser localStorage", "CSS styles", "Backend API handlers", "Client query params"}, CorrectOption: 2},
	}
}

func EnsureSeeded(ctx context.Context, db *mongo.Database) error {
	count, err := db.Collection("items").CountDocuments(ctx, bson.M{})
	if err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	log.Println("[Seed] Empty database detected — seeding competition fixtures...")
	return SeedAll(ctx, db, false)
}

func SeedAll(ctx context.Context, db *mongo.Database, reset bool) error {
	if reset {
		for _, col := range []string{"users", "items", "records", "audit_logs"} {
			_ = db.Collection(col).Drop(ctx)
		}
	}

	now := time.Now().UTC()
	userHash, _ := bcrypt.GenerateFromPassword([]byte("DemoUser@123"), 10)
	adminHash, _ := bcrypt.GenerateFromPassword([]byte("DemoAdmin@123"), 10)
	superHash, _ := bcrypt.GenerateFromPassword([]byte("SuperAdmin@123"), 10)

	users := []models.User{
		{UserCode: "GST001", Name: "Demo Guest", Email: "user@demo.local", Password: string(userHash), Role: "guest", CreatedAt: now},
		{UserCode: "GST002", Name: "Alice Sharma", Email: "alice@demo.local", Password: string(userHash), Role: "guest", CreatedAt: now},
		{UserCode: "ADM001", Name: "Operations Admin", Email: "admin@demo.local", Password: string(adminHash), Role: "admin", CreatedAt: now},
		{UserCode: "SUP001", Name: "Super Admin", Email: "superadmin@demo.local", Password: string(superHash), Role: "super_admin", CreatedAt: now},
	}
	for _, u := range users {
		_, _ = db.Collection("users").UpdateOne(
			ctx,
			bson.M{"email": u.Email},
			bson.M{"$setOnInsert": u},
			options.Update().SetUpsert(true),
		)
	}

	items := []models.PrimaryItem{
		{Slug: "listing-01", Title: "Solstice Beachfront Villa", Subtitle: "Goa Series", Description: "Private pool steps from Morjim sands", Category: "Goa", Price: 185.00, Capacity: 6, Rating: 4.9, RatingCount: 11, ImageURL: "/samples/item-01.svg", Status: "active", Location: "Goa", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-01.svg", "/samples/item-02.svg", "/samples/item-03.svg"}, Variants: defaultVariants(185.00, 6), CreatedAt: now.Add(-time.Duration(1) * time.Hour), UpdatedAt: now},
		{Slug: "listing-02", Title: "Palm Courtyard Studio", Subtitle: "Goa Series", Description: "Sunlit heritage Portuguese-style suite", Category: "Goa", Price: 95.00, Capacity: 2, Rating: 4.8, RatingCount: 12, ImageURL: "/samples/item-02.svg", Status: "active", Location: "Goa", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-02.svg", "/samples/item-03.svg", "/samples/item-04.svg"}, Variants: defaultVariants(95.00, 2), CreatedAt: now.Add(-time.Duration(2) * time.Hour), UpdatedAt: now},
		{Slug: "listing-03", Title: "Anjuna Cliffside Loft", Subtitle: "Goa Series", Description: "Panoramic Arabian Sea sunset terrace", Category: "Goa", Price: 145.00, Capacity: 4, Rating: 4.8, RatingCount: 13, ImageURL: "/samples/item-03.svg", Status: "active", Location: "Goa", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-03.svg", "/samples/item-04.svg", "/samples/item-05.svg"}, Variants: defaultVariants(145.00, 4), CreatedAt: now.Add(-time.Duration(3) * time.Hour), UpdatedAt: now},
		{Slug: "listing-04", Title: "Baga Lagoon Cottage", Subtitle: "Goa Series", Description: "Quiet garden retreat with hammock deck", Category: "Goa", Price: 82.00, Capacity: 3, Rating: 4.6, RatingCount: 14, ImageURL: "/samples/item-04.svg", Status: "active", Location: "Goa", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-04.svg", "/samples/item-05.svg", "/samples/item-06.svg"}, Variants: defaultVariants(82.00, 3), CreatedAt: now.Add(-time.Duration(4) * time.Hour), UpdatedAt: now},
		{Slug: "listing-05", Title: "Mandrem Bamboo Eco-Pod", Subtitle: "Goa Series", Description: "Sustainable coastal cabin near dunes", Category: "Goa", Price: 70.00, Capacity: 2, Rating: 4.5, RatingCount: 15, ImageURL: "/samples/item-05.svg", Status: "active", Location: "Goa", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-05.svg", "/samples/item-06.svg", "/samples/item-07.svg"}, Variants: defaultVariants(70.00, 2), CreatedAt: now.Add(-time.Duration(5) * time.Hour), UpdatedAt: now},
		{Slug: "listing-06", Title: "Assagao Heritage Manor", Subtitle: "Goa Series", Description: "Restored 4-bedroom courtyard residence", Category: "Goa", Price: 240.00, Capacity: 8, Rating: 4.7, RatingCount: 16, ImageURL: "/samples/item-06.svg", Status: "active", Location: "Goa", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-06.svg", "/samples/item-07.svg", "/samples/item-08.svg"}, Variants: defaultVariants(240.00, 8), CreatedAt: now.Add(-time.Duration(6) * time.Hour), UpdatedAt: now},
		{Slug: "listing-07", Title: "Pinecrest A-Frame Cabin", Subtitle: "Manali Series", Description: "Wood-burning fireplace overlooking snow peaks", Category: "Manali", Price: 130.00, Capacity: 4, Rating: 4.9, RatingCount: 17, ImageURL: "/samples/item-07.svg", Status: "active", Location: "Manali", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-07.svg", "/samples/item-08.svg", "/samples/item-09.svg"}, Variants: defaultVariants(130.00, 4), CreatedAt: now.Add(-time.Duration(7) * time.Hour), UpdatedAt: now},
		{Slug: "listing-08", Title: "Beas River Chalet", Subtitle: "Manali Series", Description: "Timber balcony above roaring alpine stream", Category: "Manali", Price: 112.00, Capacity: 4, Rating: 4.7, RatingCount: 18, ImageURL: "/samples/item-08.svg", Status: "active", Location: "Manali", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-08.svg", "/samples/item-09.svg", "/samples/item-10.svg"}, Variants: defaultVariants(112.00, 4), CreatedAt: now.Add(-time.Duration(8) * time.Hour), UpdatedAt: now},
		{Slug: "listing-09", Title: "Solang Cedar Loft", Subtitle: "Manali Series", Description: "Ski-access mountain apartment with heated floors", Category: "Manali", Price: 120.00, Capacity: 3, Rating: 4.6, RatingCount: 19, ImageURL: "/samples/item-09.svg", Status: "active", Location: "Manali", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-09.svg", "/samples/item-10.svg", "/samples/item-11.svg"}, Variants: defaultVariants(120.00, 3), CreatedAt: now.Add(-time.Duration(9) * time.Hour), UpdatedAt: now},
		{Slug: "listing-10", Title: "Old Manali Orchard House", Subtitle: "Manali Series", Description: "Apple orchard cottage with workspace fiber", Category: "Manali", Price: 78.00, Capacity: 2, Rating: 4.5, RatingCount: 20, ImageURL: "/samples/item-10.svg", Status: "active", Location: "Manali", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-10.svg", "/samples/item-11.svg", "/samples/item-12.svg"}, Variants: defaultVariants(78.00, 2), CreatedAt: now.Add(-time.Duration(10) * time.Hour), UpdatedAt: now},
		{Slug: "listing-11", Title: "Himalayan Glass Dome", Subtitle: "Manali Series", Description: "Stargazing geodesic suite in Vashisht", Category: "Manali", Price: 165.00, Capacity: 2, Rating: 4.8, RatingCount: 21, ImageURL: "/samples/item-11.svg", Status: "active", Location: "Manali", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-11.svg", "/samples/item-12.svg", "/samples/item-13.svg"}, Variants: defaultVariants(165.00, 2), CreatedAt: now.Add(-time.Duration(11) * time.Hour), UpdatedAt: now},
		{Slug: "listing-12", Title: "Hampta Trail Basecamp", Subtitle: "Manali Series", Description: "Cozy trekker bunkhouse and private room", Category: "Manali", Price: 55.00, Capacity: 5, Rating: 4.4, RatingCount: 22, ImageURL: "/samples/item-12.svg", Status: "active", Location: "Manali", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-12.svg", "/samples/item-13.svg", "/samples/item-14.svg"}, Variants: defaultVariants(55.00, 5), CreatedAt: now.Add(-time.Duration(12) * time.Hour), UpdatedAt: now},
		{Slug: "listing-13", Title: "Haveli Sandstone Suite", Subtitle: "Jaipur Series", Description: "Hand-carved jharokha balcony in Pink City", Category: "Jaipur", Price: 118.00, Capacity: 3, Rating: 4.8, RatingCount: 23, ImageURL: "/samples/item-13.svg", Status: "active", Location: "Jaipur", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-13.svg", "/samples/item-14.svg", "/samples/item-15.svg"}, Variants: defaultVariants(118.00, 3), CreatedAt: now.Add(-time.Duration(13) * time.Hour), UpdatedAt: now},
		{Slug: "listing-14", Title: "Amer Fort View Terrace", Subtitle: "Jaipur Series", Description: "Rooftop dining loft overlooking Aravalli hills", Category: "Jaipur", Price: 140.00, Capacity: 4, Rating: 4.7, RatingCount: 24, ImageURL: "/samples/item-14.svg", Status: "active", Location: "Jaipur", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-14.svg", "/samples/item-15.svg", "/samples/item-16.svg"}, Variants: defaultVariants(140.00, 4), CreatedAt: now.Add(-time.Duration(14) * time.Hour), UpdatedAt: now},
		{Slug: "listing-15", Title: "Bani Park Garden Haveli", Subtitle: "Jaipur Series", Description: "Quiet boutique rooms with courtyard pool", Category: "Jaipur", Price: 88.00, Capacity: 2, Rating: 4.6, RatingCount: 25, ImageURL: "/samples/item-15.svg", Status: "active", Location: "Jaipur", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-15.svg", "/samples/item-16.svg", "/samples/item-17.svg"}, Variants: defaultVariants(88.00, 2), CreatedAt: now.Add(-time.Duration(15) * time.Hour), UpdatedAt: now},
		{Slug: "listing-16", Title: "Jaipur Artist Residency", Subtitle: "Jaipur Series", Description: "Vibrant sunlit studio near Johari Bazaar", Category: "Jaipur", Price: 64.00, Capacity: 2, Rating: 4.4, RatingCount: 26, ImageURL: "/samples/item-16.svg", Status: "active", Location: "Jaipur", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-16.svg", "/samples/item-17.svg", "/samples/item-18.svg"}, Variants: defaultVariants(64.00, 2), CreatedAt: now.Add(-time.Duration(16) * time.Hour), UpdatedAt: now},
		{Slug: "listing-17", Title: "Royal Courtyard Duplex", Subtitle: "Jaipur Series", Description: "Two-floor heritage wing for families", Category: "Jaipur", Price: 195.00, Capacity: 6, Rating: 4.5, RatingCount: 27, ImageURL: "/samples/item-17.svg", Status: "active", Location: "Jaipur", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-17.svg", "/samples/item-18.svg", "/samples/item-19.svg"}, Variants: defaultVariants(195.00, 6), CreatedAt: now.Add(-time.Duration(17) * time.Hour), UpdatedAt: now},
		{Slug: "listing-18", Title: "Community Free Stay Trial", Subtitle: "Jaipur Series", Description: "Zero-cost promotional one-night trial room", Category: "Jaipur", Price: 0.00, Capacity: 2, Rating: 4.2, RatingCount: 28, ImageURL: "/samples/item-18.svg", Status: "active", Location: "Jaipur", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-18.svg", "/samples/item-19.svg", "/samples/item-20.svg"}, Variants: defaultVariants(0.00, 2), CreatedAt: now.Add(-time.Duration(18) * time.Hour), UpdatedAt: now},
		{Slug: "listing-19", Title: "Ganga Riverside Ashram Loft", Subtitle: "Rishikesh Series", Description: "Morning yoga deck facing river rapids", Category: "Rishikesh", Price: 76.00, Capacity: 2, Rating: 4.8, RatingCount: 29, ImageURL: "/samples/item-19.svg", Status: "active", Location: "Rishikesh", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-19.svg", "/samples/item-20.svg", "/samples/item-21.svg"}, Variants: defaultVariants(76.00, 2), CreatedAt: now.Add(-time.Duration(19) * time.Hour), UpdatedAt: now},
		{Slug: "listing-20", Title: "Tapovan Cedar Suite", Subtitle: "Rishikesh Series", Description: "Minimalist quiet retreat near Laxman Jhula", Category: "Rishikesh", Price: 68.00, Capacity: 3, Rating: 4.6, RatingCount: 30, ImageURL: "/samples/item-20.svg", Status: "active", Location: "Rishikesh", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-20.svg", "/samples/item-21.svg", "/samples/item-22.svg"}, Variants: defaultVariants(68.00, 3), CreatedAt: now.Add(-time.Duration(20) * time.Hour), UpdatedAt: now},
		{Slug: "listing-21", Title: "Neelkanth Forest Cabin", Subtitle: "Rishikesh Series", Description: "Secluded woodland stay with mountain mist", Category: "Rishikesh", Price: 98.00, Capacity: 4, Rating: 4.7, RatingCount: 31, ImageURL: "/samples/item-21.svg", Status: "active", Location: "Rishikesh", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-21.svg", "/samples/item-22.svg", "/samples/item-23.svg"}, Variants: defaultVariants(98.00, 4), CreatedAt: now.Add(-time.Duration(21) * time.Hour), UpdatedAt: now},
		{Slug: "listing-22", Title: "Shivpuri Camp Pavilion", Subtitle: "Rishikesh Series", Description: "Luxury canvas suite with private bath", Category: "Rishikesh", Price: 85.00, Capacity: 3, Rating: 4.5, RatingCount: 32, ImageURL: "/samples/item-22.svg", Status: "active", Location: "Rishikesh", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-22.svg", "/samples/item-23.svg", "/samples/item-24.svg"}, Variants: defaultVariants(85.00, 3), CreatedAt: now.Add(-time.Duration(22) * time.Hour), UpdatedAt: now},
		{Slug: "listing-23", Title: "Himalayan Wellness Villa", Subtitle: "Rishikesh Series", Description: "Plunge pool and herbal tea veranda", Category: "Rishikesh", Price: 160.00, Capacity: 5, Rating: 4.9, RatingCount: 33, ImageURL: "/samples/item-23.svg", Status: "active", Location: "Rishikesh", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-23.svg", "/samples/item-24.svg", "/samples/item-01.svg"}, Variants: defaultVariants(160.00, 5), CreatedAt: now.Add(-time.Duration(23) * time.Hour), UpdatedAt: now},
		{Slug: "listing-24", Title: "Zero-Capacity Maintenance Wing", Subtitle: "Goa Series", Description: "Temporarily unavailable 0-guest fixture", Category: "Goa", Price: 110.00, Capacity: 0, Rating: 4.1, RatingCount: 34, ImageURL: "/samples/item-24.svg", Status: "active", Location: "Goa", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-24.svg", "/samples/item-01.svg", "/samples/item-02.svg"}, Variants: defaultVariants(110.00, 0), CreatedAt: now.Add(-time.Duration(24) * time.Hour), UpdatedAt: now},
		{Slug: "listing-25", Title: "Expired Winter Retreat", Subtitle: "Manali Series", Description: "Past seasonal availability deadline", Category: "Manali", Price: 90.00, Capacity: 4, Rating: 4.0, RatingCount: 35, ImageURL: "/samples/item-25.svg", Status: "expired", Location: "Manali", ExpiresAt: ptrTime(now.AddDate(0, 0, -7)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Gallery: []string{"/samples/item-25.svg", "/samples/item-02.svg", "/samples/item-03.svg"}, Variants: defaultVariants(90.00, 4), CreatedAt: now.Add(-time.Duration(25) * time.Hour), UpdatedAt: now},
		{Slug: "listing-26", Title: "Aravalli Stone Bungalow", Subtitle: "Jaipur Series", Description: "Private lawn and evening bonfire pit", Category: "Jaipur", Price: 132.00, Capacity: 4, Rating: 4.5, RatingCount: 36, ImageURL: "", Status: "active", Location: "Jaipur", ExpiresAt: ptrTime(now.AddDate(0, 2, 0)), Amenities: []string{"High-Speed WiFi", "24/7 Self Check-in", "Workspace Desk", "Mountain/Coastal View"}, CleaningFee: 25.00, Variants: defaultVariants(132.00, 4), CreatedAt: now.Add(-time.Duration(26) * time.Hour), UpdatedAt: now},
	}

	for _, item := range items {
		_, _ = db.Collection("items").UpdateOne(
			ctx,
			bson.M{"slug": item.Slug},
			bson.M{"$setOnInsert": item},
			options.Update().SetUpsert(true),
		)
	}

	var demoUser models.User
	_ = db.Collection("users").FindOne(ctx, bson.M{"email": "user@demo.local"}).Decode(&demoUser)
	var aliceUser models.User
	_ = db.Collection("users").FindOne(ctx, bson.M{"email": "alice@demo.local"}).Decode(&aliceUser)

	cur, _ := db.Collection("items").Find(ctx, bson.M{}, options.Find().SetLimit(8))
	var seededItems []models.PrimaryItem
	if cur != nil {
		_ = cur.All(ctx, &seededItems)
		cur.Close(ctx)
	}

	statuses := []string{"pending", "confirmed", "cancelled", "completed", "pending", "confirmed", "completed", "cancelled"}
	for i, it := range seededItems {
		ref := fmt.Sprintf("BKG-%04d", 1001+i)
		u := demoUser
		if i%2 == 1 {
			u = aliceUser
		}
		ci := now.AddDate(0, 0, i+1)
		co := now.AddDate(0, 0, i+3)
		score := 2
		if i == 2 {
			score = 0
		} else if i%2 == 1 {
			score = 3
		}
		rec := models.SecondaryRecord{
			ReferenceCode: ref,
			UserID:        u.ID,
			UserEmail:     u.Email,
			UserName:      u.Name,
			TargetID:      it.ID,
			TargetTitle:   it.Title,
			VariantLabel:  "Standard",
			Quantity:      1,
			UnitPrice:     it.Price,
			TotalPrice:    it.Price,
			CheckIn:       &ci,
			CheckOut:      &co,
			Status:        statuses[i%len(statuses)],
			Progress:      (i % 3) * 33,
			QuizScore:     score,
			QuizSubmitted: i%2 == 0,
			CreatedAt:     now.Add(-time.Duration(i+1) * time.Hour),
			UpdatedAt:     now,
		}
		_, _ = db.Collection("records").UpdateOne(
			ctx,
			bson.M{"referenceCode": ref},
			bson.M{"$setOnInsert": rec},
			options.Update().SetUpsert(true),
		)
	}

	auditCount, _ := db.Collection("audit_logs").CountDocuments(ctx, bson.M{})
	if auditCount == 0 {
		var logs []interface{}
		for i := 1; i <= 26; i++ {
			logs = append(logs, models.AuditLog{
				ID:         primitive.NewObjectID(),
				ActorEmail: "admin@demo.local",
				ActorRole:  "admin",
				Action:     fmt.Sprintf("seed_event_%02d", i),
				Resource:   "listing",
				Details:    fmt.Sprintf("Seeded audit fixture #%02d", i),
				CreatedAt:  now.Add(-time.Duration(i) * time.Minute),
			})
		}
		_, _ = db.Collection("audit_logs").InsertMany(ctx, logs)
	}

	log.Printf("[Seed] Ready: %d items, 4 accounts, %d audit logs", len(items), 26)
	return nil
}