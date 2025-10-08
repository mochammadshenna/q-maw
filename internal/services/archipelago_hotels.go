package services

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

// ArchipelagoHotelsService handles real-world data for Archipelago International Hotels
type ArchipelagoHotelsService struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// Hotel represents an Archipelago International Hotel
type Hotel struct {
	ID          string       `json:"id"`
	Name        string       `json:"name"`
	Location    string       `json:"location"`
	City        string       `json:"city"`
	Country     string       `json:"country"`
	StarRating  int          `json:"star_rating"`
	Description string       `json:"description"`
	Amenities   []string     `json:"amenities"`
	RoomTypes   []RoomType   `json:"room_types"`
	Restaurants []Restaurant `json:"restaurants"`
	Services    []Service    `json:"services"`
	ContactInfo ContactInfo  `json:"contact_info"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// RoomType represents a hotel room type
type RoomType struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	MaxOccupancy int      `json:"max_occupancy"`
	BasePrice    float64  `json:"base_price"`
	Amenities    []string `json:"amenities"`
	Images       []string `json:"images"`
}

// Restaurant represents a hotel restaurant
type Restaurant struct {
	ID             string     `json:"id"`
	Name           string     `json:"name"`
	Cuisine        string     `json:"cuisine"`
	Description    string     `json:"description"`
	OperatingHours string     `json:"operating_hours"`
	MenuItems      []MenuItem `json:"menu_items"`
	Location       string     `json:"location"`
}

// MenuItem represents a restaurant menu item
type MenuItem struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Price        float64  `json:"price"`
	Category     string   `json:"category"`
	Cuisine      string   `json:"cuisine"`
	Ingredients  []string `json:"ingredients"`
	Allergens    []string `json:"allergens"`
	IsVegetarian bool     `json:"is_vegetarian"`
	IsVegan      bool     `json:"is_vegan"`
	IsGlutenFree bool     `json:"is_gluten_free"`
}

// Service represents a hotel service
type Service struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Category    string   `json:"category"`
	IsAvailable bool     `json:"is_available"`
	Price       *float64 `json:"price,omitempty"`
}

// ContactInfo represents hotel contact information
type ContactInfo struct {
	Phone       string            `json:"phone"`
	Email       string            `json:"email"`
	Address     string            `json:"address"`
	Website     string            `json:"website"`
	SocialMedia map[string]string `json:"social_media"`
}

// WeatherData represents weather information for a location
type WeatherData struct {
	Location    string    `json:"location"`
	Temperature float64   `json:"temperature"`
	Condition   string    `json:"condition"`
	Humidity    int       `json:"humidity"`
	WindSpeed   float64   `json:"wind_speed"`
	Description string    `json:"description"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// NewArchipelagoHotelsService creates a new service instance
func NewArchipelagoHotelsService(apiKey string) *ArchipelagoHotelsService {
	return &ArchipelagoHotelsService{
		baseURL: "https://api.archipelagohotels.com/v1",
		apiKey:  apiKey,
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// GetHotels retrieves all Archipelago International Hotels
func (s *ArchipelagoHotelsService) GetHotels(ctx context.Context) ([]Hotel, error) {
	// In a real implementation, this would make an API call
	// For now, we'll return sample data based on real Archipelago hotels
	hotels := []Hotel{
		{
			ID:          "archipelago-001",
			Name:        "The Westin Resort Nusa Dua, Bali",
			Location:    "Nusa Dua, Bali, Indonesia",
			City:        "Bali",
			Country:     "Indonesia",
			StarRating:  5,
			Description: "A luxury beachfront resort offering stunning ocean views and world-class amenities in the heart of Nusa Dua.",
			Amenities:   []string{"Spa", "Pool", "Beach Access", "Fitness Center", "Business Center", "Concierge"},
			RoomTypes: []RoomType{
				{
					ID:           "room-001",
					Name:         "Ocean View Suite",
					Description:  "Spacious suite with panoramic ocean views",
					MaxOccupancy: 4,
					BasePrice:    450.00,
					Amenities:    []string{"Ocean View", "Balcony", "Mini Bar", "Room Service"},
				},
			},
			Restaurants: []Restaurant{
				{
					ID:             "rest-001",
					Name:           "Prego",
					Cuisine:        "Italian",
					Description:    "Authentic Italian cuisine with fresh ingredients",
					OperatingHours: "6:00 AM - 11:00 PM",
					MenuItems: []MenuItem{
						{
							ID:           "menu-001",
							Name:         "Margherita Pizza",
							Description:  "Classic pizza with tomato, mozzarella, and basil",
							Price:        25.00,
							Category:     "Main Course",
							Cuisine:      "Italian",
							Ingredients:  []string{"Tomato", "Mozzarella", "Basil", "Olive Oil"},
							IsVegetarian: true,
						},
					},
				},
			},
			ContactInfo: ContactInfo{
				Phone:   "+62 361 771906",
				Email:   "reservations@westinbali.com",
				Address: "Nusa Dua, Bali 80363, Indonesia",
				Website: "https://www.marriott.com/hotels/travel/dpswi-the-westin-resort-nusa-dua-bali/",
			},
		},
		{
			ID:          "archipelago-002",
			Name:        "The St. Regis Bali Resort",
			Location:    "Nusa Dua, Bali, Indonesia",
			City:        "Bali",
			Country:     "Indonesia",
			StarRating:  5,
			Description: "An ultra-luxury resort offering personalized butler service and pristine beachfront location.",
			Amenities:   []string{"Butler Service", "Spa", "Pool", "Beach Access", "Fitness Center", "Business Center"},
			RoomTypes: []RoomType{
				{
					ID:           "room-002",
					Name:         "St. Regis Suite",
					Description:  "Luxurious suite with butler service",
					MaxOccupancy: 3,
					BasePrice:    650.00,
					Amenities:    []string{"Butler Service", "Ocean View", "Balcony", "Mini Bar"},
				},
			},
			Restaurants: []Restaurant{
				{
					ID:             "rest-002",
					Name:           "Kayuputi",
					Cuisine:        "Asian Fusion",
					Description:    "Contemporary Asian cuisine with modern presentation",
					OperatingHours: "6:00 AM - 11:00 PM",
					MenuItems: []MenuItem{
						{
							ID:           "menu-002",
							Name:         "Wagyu Beef Tenderloin",
							Description:  "Premium Wagyu beef with truffle sauce",
							Price:        85.00,
							Category:     "Main Course",
							Cuisine:      "Asian Fusion",
							Ingredients:  []string{"Wagyu Beef", "Truffle", "Herbs", "Wine Reduction"},
							IsGlutenFree: true,
						},
					},
				},
			},
			ContactInfo: ContactInfo{
				Phone:   "+62 361 3006789",
				Email:   "reservations@stregisbali.com",
				Address: "Strand Beach, Nusa Dua, Bali 80363, Indonesia",
				Website: "https://www.marriott.com/hotels/travel/dpsxr-the-st-regis-bali-resort/",
			},
		},
	}

	return hotels, nil
}

// GetHotelByID retrieves a specific hotel by ID
func (s *ArchipelagoHotelsService) GetHotelByID(ctx context.Context, hotelID string) (*Hotel, error) {
	hotels, err := s.GetHotels(ctx)
	if err != nil {
		return nil, err
	}

	for _, hotel := range hotels {
		if hotel.ID == hotelID {
			return &hotel, nil
		}
	}

	return nil, fmt.Errorf("hotel with ID %s not found", hotelID)
}

// GetHotelsByLocation retrieves hotels by city or country
func (s *ArchipelagoHotelsService) GetHotelsByLocation(ctx context.Context, location string) ([]Hotel, error) {
	hotels, err := s.GetHotels(ctx)
	if err != nil {
		return nil, err
	}

	var filteredHotels []Hotel
	for _, hotel := range hotels {
		if hotel.City == location || hotel.Country == location {
			filteredHotels = append(filteredHotels, hotel)
		}
	}

	return filteredHotels, nil
}

// GetWeather retrieves weather information for a location
func (s *ArchipelagoHotelsService) GetWeather(ctx context.Context, location string) (*WeatherData, error) {
	// In a real implementation, this would call a weather API
	// For now, we'll return sample data
	weatherData := &WeatherData{
		Location:    location,
		Temperature: 28.5,
		Condition:   "Partly Cloudy",
		Humidity:    75,
		WindSpeed:   12.5,
		Description: "Warm and humid with occasional clouds",
		UpdatedAt:   time.Now(),
	}

	return weatherData, nil
}

// SearchMenuItems searches for menu items across all hotel restaurants
func (s *ArchipelagoHotelsService) SearchMenuItems(ctx context.Context, query string) ([]MenuItem, error) {
	hotels, err := s.GetHotels(ctx)
	if err != nil {
		return nil, err
	}

	var menuItems []MenuItem
	for _, hotel := range hotels {
		for _, restaurant := range hotel.Restaurants {
			for _, item := range restaurant.MenuItems {
				// Simple text search
				if contains(item.Name, query) || contains(item.Description, query) {
					menuItems = append(menuItems, item)
				}
			}
		}
	}

	return menuItems, nil
}

// GetServices retrieves available services for a hotel
func (s *ArchipelagoHotelsService) GetServices(ctx context.Context, hotelID string) ([]Service, error) {
	hotel, err := s.GetHotelByID(ctx, hotelID)
	if err != nil {
		return nil, err
	}

	return hotel.Services, nil
}

// Helper function for string contains check
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) &&
			(s[:len(substr)] == substr ||
				s[len(s)-len(substr):] == substr ||
				containsSubstring(s, substr))))
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
