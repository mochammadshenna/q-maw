# Q-MAW Development Standards

## Overview

This document outlines the development standards and best practices for Q-MAW, emphasizing clean code architecture, maintainability, and relevance to the hospitality industry (especially hotel management) while maintaining developer optimization standards. All implementations use structured logging with `github.com/firebase/genkit/go/core/logger`.

## Table of Contents

1. [Code Quality Standards](#code-quality-standards)
2. [Architecture Principles](#architecture-principles)
3. [Naming Conventions](#naming-conventions)
4. [Hospitality Industry Focus](#hospitality-industry-focus)
5. [Developer Optimization](#developer-optimization)
6. [Prompt Engineering Standards](#prompt-engineering-standards)
7. [Testing Standards](#testing-standards)
8. [Documentation Standards](#documentation-standards)
9. [Performance Standards](#performance-standards)
10. [Security Standards](#security-standards)

## Code Quality Standards

### 1. Clean Code Principles

#### Function Design

```go
// ✅ Good: Single responsibility, clear naming
func generateMenuRecommendation(ctx context.Context, guestPreferences GuestPreferences) (*MenuRecommendation, error) {
    // Implementation
}

// ❌ Bad: Multiple responsibilities, unclear naming
func process(ctx context.Context, data interface{}) (interface{}, error) {
    // Implementation
}
```

#### Logging Standards

All logging must use the structured logging pattern with `github.com/firebase/genkit/go/core/logger`:

```go
// ✅ Good: Structured logging with context
func generateMenuRecommendation(ctx context.Context, guestPreferences GuestPreferences) (*MenuRecommendation, error) {
    logger.FromContext(ctx).Info("Starting menu recommendation generation",
        "guest_id", guestPreferences.GuestID,
        "dietary_restrictions", guestPreferences.DietaryRestrictions,
        "cuisine_preferences", guestPreferences.CuisinePreferences,
    )

    recommendation, err := processRecommendation(ctx, guestPreferences)
    if err != nil {
        logger.FromContext(ctx).Error("Menu recommendation generation failed",
            "guest_id", guestPreferences.GuestID,
            "error", err,
            "preferences", guestPreferences,
        )
        return nil, fmt.Errorf("recommendation generation failed: %w", err)
    }

    logger.FromContext(ctx).Info("Menu recommendation generated successfully",
        "guest_id", guestPreferences.GuestID,
        "recommendation_count", len(recommendation.Items),
        "generation_time_ms", recommendation.GenerationTime.Milliseconds(),
    )

    return recommendation, nil
}

// ❌ Bad: Unstructured logging
func generateMenuRecommendation(ctx context.Context, guestPreferences GuestPreferences) (*MenuRecommendation, error) {
    log.Printf("Generating recommendation for guest %s", guestPreferences.GuestID)
    // ... implementation
    log.Printf("Error: %v", err)
}
```

#### Error Handling

```go
// ✅ Good: Specific error types and context
type MenuGenerationError struct {
    Operation string
    Reason    string
    Err       error
}

func (e *MenuGenerationError) Error() string {
    return fmt.Sprintf("menu generation failed during %s: %s - %v", e.Operation, e.Reason, e.Err)
}

// ❌ Bad: Generic error handling
func generateMenu() error {
    if err != nil {
        return err
    }
}
```

#### Code Organization

```go
// ✅ Good: Logical grouping and clear structure
type MenuService struct {
    repository MenuRepository
    validator  MenuValidator
    cache      MenuCache
}

func (s *MenuService) CreateMenu(ctx context.Context, req CreateMenuRequest) (*Menu, error) {
    // Validation
    if err := s.validator.Validate(req); err != nil {
        return nil, fmt.Errorf("validation failed: %w", err)
    }
    
    // Business logic
    menu := &Menu{
        Name:        req.Name,
        Description: req.Description,
        CreatedAt:   time.Now(),
    }
    
    // Persistence
    return s.repository.Save(ctx, menu)
}
```

### 2. SOLID Principles

#### Single Responsibility Principle

```go
// ✅ Good: Each struct has a single responsibility
type MenuValidator struct{}

func (v *MenuValidator) Validate(req CreateMenuRequest) error {
    // Validation logic only
}

type MenuRepository struct{}

func (r *MenuRepository) Save(ctx context.Context, menu *Menu) (*Menu, error) {
    // Persistence logic only
}

type MenuService struct {
    validator MenuValidator
    repo     MenuRepository
}

func (s *MenuService) CreateMenu(ctx context.Context, req CreateMenuRequest) (*Menu, error) {
    // Orchestration logic only
}
```

#### Open/Closed Principle

```go
// ✅ Good: Open for extension, closed for modification
type MenuProcessor interface {
    Process(ctx context.Context, menu *Menu) error
}

type VegetarianMenuProcessor struct{}
func (p *VegetarianMenuProcessor) Process(ctx context.Context, menu *Menu) error {
    // Vegetarian-specific processing
}

type VeganMenuProcessor struct{}
func (p *VeganMenuProcessor) Process(ctx context.Context, menu *Menu) error {
    // Vegan-specific processing
}
```

### 3. Go-Specific Standards

#### Package Organization

```go
// ✅ Good: Clear package structure
package menu

import (
    "context"
    "fmt"
    "time"
    
    "q-maw/internal/types"
    "q-maw/internal/validation"
)
```

#### Interface Design

```go
// ✅ Good: Small, focused interfaces
type MenuRepository interface {
    Save(ctx context.Context, menu *Menu) (*Menu, error)
    FindByID(ctx context.Context, id string) (*Menu, error)
    List(ctx context.Context, filters MenuFilters) ([]*Menu, error)
}

// ❌ Bad: Large, unfocused interfaces
type MenuService interface {
    Save(context.Context, *Menu) (*Menu, error)
    FindByID(context.Context, string) (*Menu, error)
    List(context.Context, MenuFilters) ([]*Menu, error)
    Validate(*Menu) error
    Process(*Menu) error
    Cache(*Menu) error
    // ... many more methods
}
```

## Architecture Principles

### 1. Layered Architecture

```go
// ✅ Good: Clear separation of concerns
type MenuHandler struct {
    service MenuService
    logger  Logger
}

func (h *MenuHandler) CreateMenu(c *gin.Context) {
    var req CreateMenuRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        h.logger.Error("invalid request", "error", err)
        c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request"})
        return
    }
    
    menu, err := h.service.CreateMenu(c.Request.Context(), req)
    if err != nil {
        h.logger.Error("failed to create menu", "error", err)
        c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
        return
    }
    
    c.JSON(http.StatusCreated, menu)
}
```

### 2. Dependency Injection

```go
// ✅ Good: Dependencies injected through constructor
type MenuService struct {
    repository MenuRepository
    validator  MenuValidator
    cache      MenuCache
    logger     Logger
}

func NewMenuService(repo MenuRepository, validator MenuValidator, cache MenuCache, logger Logger) *MenuService {
    return &MenuService{
        repository: repo,
        validator:  validator,
        cache:      cache,
        logger:     logger,
    }
}
```

### 3. Configuration Management

```go
// ✅ Good: Centralized configuration
type Config struct {
    Server   ServerConfig   `mapstructure:"server"`
    Database DatabaseConfig `mapstructure:"database"`
    AI       AIConfig       `mapstructure:"ai"`
    Cache    CacheConfig    `mapstructure:"cache"`
}

type ServerConfig struct {
    Port         int           `mapstructure:"port"`
    ReadTimeout  time.Duration `mapstructure:"read_timeout"`
    WriteTimeout time.Duration `mapstructure:"write_timeout"`
}

func LoadConfig() (*Config, error) {
    var config Config
    if err := viper.Unmarshal(&config); err != nil {
        return nil, fmt.Errorf("failed to unmarshal config: %w", err)
    }
    return &config, nil
}
```

## Naming Conventions

### 1. General Naming Rules

```go
// ✅ Good: Clear, descriptive names
type MenuRecommendation struct {
    ID          string    `json:"id"`
    GuestID     string    `json:"guest_id"`
    MenuItems   []MenuItem `json:"menu_items"`
    CreatedAt   time.Time `json:"created_at"`
    Preferences GuestPreferences `json:"preferences"`
}

// ❌ Bad: Unclear, abbreviated names
type MR struct {
    ID string
    GI string
    MI []MI
    CA time.Time
    P  GP
}
```

### 2. Function Naming

```go
// ✅ Good: Verb-based function names
func GenerateMenuRecommendation(ctx context.Context, preferences GuestPreferences) (*MenuRecommendation, error)
func ValidateMenuRequest(req CreateMenuRequest) error
func ProcessGuestFeedback(feedback GuestFeedback) (*FeedbackAnalysis, error)

// ❌ Bad: Noun-based or unclear function names
func MenuRecommendation(ctx context.Context, preferences GuestPreferences) (*MenuRecommendation, error)
func MenuRequest(req CreateMenuRequest) error
func Feedback(feedback GuestFeedback) (*FeedbackAnalysis, error)
```

### 3. Variable Naming

```go
// ✅ Good: Descriptive variable names
func calculateMenuNutrition(menuItems []MenuItem) NutritionInfo {
    totalCalories := 0
    totalProtein := 0.0
    totalCarbs := 0.0
    totalFat := 0.0
    
    for _, item := range menuItems {
        totalCalories += item.Calories
        totalProtein += item.Protein
        totalCarbs += item.Carbohydrates
        totalFat += item.Fat
    }
    
    return NutritionInfo{
        Calories:      totalCalories,
        Protein:       totalProtein,
        Carbohydrates: totalCarbs,
        Fat:           totalFat,
    }
}
```

## Hospitality Industry Focus

### 1. Domain-Specific Types

```go
// ✅ Good: Hospitality-specific domain types
type GuestPreferences struct {
    DietaryRestrictions []string `json:"dietary_restrictions"`
    Allergies          []string `json:"allergies"`
    CuisinePreferences []string `json:"cuisine_preferences"`
    SpiceLevel         string   `json:"spice_level"`
    BudgetRange        PriceRange `json:"budget_range"`
}

type MenuItem struct {
    ID           string   `json:"id"`
    Name         string   `json:"name"`
    Description  string   `json:"description"`
    Price        float64  `json:"price"`
    Category     string   `json:"category"`
    Ingredients  []string `json:"ingredients"`
    Allergens    []string `json:"allergens"`
    Nutrition    NutritionInfo `json:"nutrition"`
    Availability AvailabilityStatus `json:"availability"`
}

type AvailabilityStatus string

const (
    Available    AvailabilityStatus = "available"
    Limited      AvailabilityStatus = "limited"
    Unavailable  AvailabilityStatus = "unavailable"
    Seasonal     AvailabilityStatus = "seasonal"
)
```

### 2. Business Logic

```go
// ✅ Good: Hospitality business logic
func (s *MenuService) RecommendMenu(ctx context.Context, guestID string) (*MenuRecommendation, error) {
    // Get guest preferences
    preferences, err := s.guestService.GetPreferences(ctx, guestID)
    if err != nil {
        return nil, fmt.Errorf("failed to get guest preferences: %w", err)
    }
    
    // Filter menu items based on preferences
    availableItems, err := s.filterByPreferences(ctx, preferences)
    if err != nil {
        return nil, fmt.Errorf("failed to filter menu items: %w", err)
    }
    
    // Apply business rules
    recommendedItems, err := s.applyBusinessRules(ctx, availableItems, preferences)
    if err != nil {
        return nil, fmt.Errorf("failed to apply business rules: %w", err)
    }
    
    return &MenuRecommendation{
        GuestID:   guestID,
        MenuItems: recommendedItems,
        CreatedAt: time.Now(),
    }, nil
}
```

### 3. Industry-Specific Validation

```go
// ✅ Good: Hospitality-specific validation
func (v *MenuValidator) ValidateMenuItem(item MenuItem) error {
    if item.Name == "" {
        return errors.New("menu item name is required")
    }
    
    if item.Price <= 0 {
        return errors.New("menu item price must be positive")
    }
    
    if len(item.Ingredients) == 0 {
        return errors.New("menu item must have at least one ingredient")
    }
    
    // Check for allergen information
    if len(item.Allergens) == 0 && containsCommonAllergens(item.Ingredients) {
        return errors.New("allergen information is required for items with common allergens")
    }
    
    return nil
}

func containsCommonAllergens(ingredients []string) bool {
    commonAllergens := []string{"nuts", "dairy", "eggs", "shellfish", "soy", "wheat", "gluten"}
    for _, ingredient := range ingredients {
        for _, allergen := range commonAllergens {
            if strings.Contains(strings.ToLower(ingredient), allergen) {
                return true
            }
        }
    }
    return false
}
```

## Developer Optimization

### 1. Performance Optimization

```go
// ✅ Good: Efficient data structures and algorithms
func (s *MenuService) SearchMenuItems(ctx context.Context, query string, filters MenuFilters) ([]MenuItem, error) {
    // Use index for fast search
    indexedItems, err := s.searchIndex.Search(ctx, query)
    if err != nil {
        return nil, fmt.Errorf("search failed: %w", err)
    }
    
    // Apply filters efficiently
    filteredItems := make([]MenuItem, 0, len(indexedItems))
    for _, item := range indexedItems {
        if s.matchesFilters(item, filters) {
            filteredItems = append(filteredItems, item)
        }
    }
    
    // Sort by relevance
    sort.Slice(filteredItems, func(i, j int) bool {
        return filteredItems[i].RelevanceScore > filteredItems[j].RelevanceScore
    })
    
    return filteredItems, nil
}
```

### 2. Memory Management

```go
// ✅ Good: Efficient memory usage
func (s *MenuService) ProcessLargeMenuDataset(ctx context.Context, items []MenuItem) error {
    // Process in batches to avoid memory issues
    batchSize := 100
    for i := 0; i < len(items); i += batchSize {
        end := i + batchSize
        if end > len(items) {
            end = len(items)
        }
        
        batch := items[i:end]
        if err := s.processBatch(ctx, batch); err != nil {
            return fmt.Errorf("failed to process batch %d-%d: %w", i, end, err)
        }
        
        // Allow garbage collection
        runtime.GC()
    }
    
    return nil
}
```

### 3. Concurrency

```go
// ✅ Good: Proper concurrency handling
func (s *MenuService) ProcessMultipleRecommendations(ctx context.Context, guestIDs []string) (map[string]*MenuRecommendation, error) {
    results := make(map[string]*MenuRecommendation)
    mu := sync.Mutex{}
    
    // Use worker pool for controlled concurrency
    semaphore := make(chan struct{}, 10) // Limit to 10 concurrent operations
    
    var wg sync.WaitGroup
    for _, guestID := range guestIDs {
        wg.Add(1)
        go func(id string) {
            defer wg.Done()
            
            semaphore <- struct{}{} // Acquire semaphore
            defer func() { <-semaphore }() // Release semaphore
            
            recommendation, err := s.RecommendMenu(ctx, id)
            if err != nil {
                s.logger.Error("failed to recommend menu", "guest_id", id, "error", err)
                return
            }
            
            mu.Lock()
            results[id] = recommendation
            mu.Unlock()
        }(guestID)
    }
    
    wg.Wait()
    return results, nil
}
```

## Prompt Engineering Standards

### 1. Standard Prompt Structure

```yaml
# ✅ Good: Standardized prompt structure
name: menu-assistant
description: AI assistant for menu recommendations in hospitality industry
version: 1.0.0

input:
  type: object
  properties:
    guest_preferences:
      type: object
      properties:
        dietary_restrictions:
          type: array
          items:
            type: string
        allergies:
          type: array
          items:
            type: string
        cuisine_preferences:
          type: array
          items:
            type: string
      required: [dietary_restrictions, allergies]

output:
  type: object
  properties:
    recommendations:
      type: array
      items:
        type: object
        properties:
          name:
            type: string
          description:
            type: string
          price:
            type: number
          nutrition_info:
            type: object
    confidence_score:
      type: number
      minimum: 0
      maximum: 1

template: |
  You are an expert menu consultant for the hospitality industry, specializing in hotel management and guest satisfaction.
  
  Your task is to provide personalized menu recommendations based on guest preferences, dietary restrictions, and allergies.
  
  Guest Preferences:
  - Dietary Restrictions: {{guest_preferences.dietary_restrictions}}
  - Allergies: {{guest_preferences.allergies}}
  - Cuisine Preferences: {{guest_preferences.cuisine_preferences}}
  
  Guidelines:
  1. Always prioritize guest safety regarding allergies
  2. Consider nutritional balance and dietary requirements
  3. Provide clear explanations for recommendations
  4. Include confidence scores for each recommendation
  5. Suggest alternatives when applicable
  
  Please provide menu recommendations that align with the guest's preferences while ensuring safety and satisfaction.
```

### 2. Prompt Quality Standards

```go
// ✅ Good: Prompt validation and quality checks
type PromptValidator struct {
    schemaValidator *jsonschema.Validator
}

func (v *PromptValidator) ValidatePrompt(prompt Prompt) error {
    // Validate input schema
    if err := v.validateSchema(prompt.InputSchema); err != nil {
        return fmt.Errorf("invalid input schema: %w", err)
    }
    
    // Validate output schema
    if err := v.validateSchema(prompt.OutputSchema); err != nil {
        return fmt.Errorf("invalid output schema: %w", err)
    }
    
    // Validate template
    if err := v.validateTemplate(prompt.Template); err != nil {
        return fmt.Errorf("invalid template: %w", err)
    }
    
    return nil
}

func (v *PromptValidator) validateTemplate(template string) error {
    // Check for required placeholders
    requiredPlaceholders := []string{"{{", "}}"}
    for _, placeholder := range requiredPlaceholders {
        if !strings.Contains(template, placeholder) {
            return fmt.Errorf("template missing required placeholder: %s", placeholder)
        }
    }
    
    // Check for balanced placeholders
    openCount := strings.Count(template, "{{")
    closeCount := strings.Count(template, "}}")
    if openCount != closeCount {
        return errors.New("unbalanced template placeholders")
    }
    
    return nil
}
```

## Testing Standards

### 1. Unit Testing

```go
// ✅ Good: Comprehensive unit tests
func TestMenuService_RecommendMenu(t *testing.T) {
    tests := []struct {
        name        string
        guestID     string
        preferences GuestPreferences
        expected    *MenuRecommendation
        expectError bool
    }{
        {
            name:    "successful recommendation",
            guestID: "guest-123",
            preferences: GuestPreferences{
                DietaryRestrictions: []string{"vegetarian"},
                Allergies:          []string{"nuts"},
                CuisinePreferences: []string{"italian"},
            },
            expectError: false,
        },
        {
            name:        "invalid guest ID",
            guestID:     "",
            preferences: GuestPreferences{},
            expectError: true,
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Setup
            mockRepo := &MockMenuRepository{}
            mockValidator := &MockMenuValidator{}
            service := NewMenuService(mockRepo, mockValidator, nil, nil)
            
            // Execute
            result, err := service.RecommendMenu(context.Background(), tt.guestID)
            
            // Assert
            if tt.expectError {
                assert.Error(t, err)
                assert.Nil(t, result)
            } else {
                assert.NoError(t, err)
                assert.NotNil(t, result)
                assert.Equal(t, tt.guestID, result.GuestID)
            }
        })
    }
}
```

### 2. Integration Testing

```go
// ✅ Good: Integration tests
func TestMenuAPI_Integration(t *testing.T) {
    // Setup test environment
    testDB := setupTestDatabase(t)
    defer testDB.Close()
    
    // Setup test server
    server := setupTestServer(t, testDB)
    defer server.Close()
    
    // Test cases
    tests := []struct {
        name           string
        request        CreateMenuRequest
        expectedStatus int
        expectedError  string
    }{
        {
            name: "valid menu creation",
            request: CreateMenuRequest{
                Name:        "Test Menu",
                Description: "Test Description",
                Category:    "main",
                Price:       25.99,
            },
            expectedStatus: http.StatusCreated,
        },
        {
            name: "invalid menu - missing name",
            request: CreateMenuRequest{
                Description: "Test Description",
                Category:    "main",
                Price:       25.99,
            },
            expectedStatus: http.StatusBadRequest,
            expectedError:  "name is required",
        },
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Execute request
            resp, err := server.Post("/api/v1/menus", tt.request)
            assert.NoError(t, err)
            defer resp.Body.Close()
            
            // Assert response
            assert.Equal(t, tt.expectedStatus, resp.StatusCode)
            
            if tt.expectedError != "" {
                var errorResp ErrorResponse
                err := json.NewDecoder(resp.Body).Decode(&errorResp)
                assert.NoError(t, err)
                assert.Contains(t, errorResp.Error, tt.expectedError)
            }
        })
    }
}
```

## Documentation Standards

### 1. Code Documentation

```go
// ✅ Good: Comprehensive code documentation
// MenuService provides business logic for menu operations in the hospitality industry.
// It handles menu recommendations, validation, and business rules specific to hotel management.
type MenuService struct {
    repository MenuRepository
    validator  MenuValidator
    cache      MenuCache
    logger     Logger
}

// RecommendMenu generates personalized menu recommendations for guests based on their preferences,
// dietary restrictions, and allergies. It applies hospitality industry best practices for
// guest satisfaction and safety.
//
// Parameters:
//   - ctx: Context for request cancellation and timeout
//   - guestID: Unique identifier for the guest
//
// Returns:
//   - *MenuRecommendation: Personalized menu recommendations
//   - error: Any error that occurred during recommendation generation
//
// Example:
//   recommendation, err := service.RecommendMenu(ctx, "guest-123")
//   if err != nil {
//       return fmt.Errorf("failed to recommend menu: %w", err)
//   }
func (s *MenuService) RecommendMenu(ctx context.Context, guestID string) (*MenuRecommendation, error) {
    // Implementation
}
```

### 2. API Documentation

```go
// ✅ Good: API documentation
// CreateMenu godoc
// @Summary Create a new menu item
// @Description Create a new menu item for the hotel restaurant with validation and business rules
// @Tags menus
// @Accept json
// @Produce json
// @Param menu body CreateMenuRequest true "Menu item details"
// @Success 201 {object} Menu "Menu item created successfully"
// @Failure 400 {object} ErrorResponse "Invalid request data"
// @Failure 500 {object} ErrorResponse "Internal server error"
// @Router /api/v1/menus [post]
func (h *MenuHandler) CreateMenu(c *gin.Context) {
    // Implementation
}
```

## Performance Standards

### 1. Response Time Standards

```go
// ✅ Good: Performance monitoring and standards
type PerformanceMetrics struct {
    ResponseTime time.Duration
    MemoryUsage  int64
    CPUUsage     float64
}

// Performance standards for hospitality industry
const (
    MaxResponseTime    = 2 * time.Second
    MaxMemoryUsage     = 100 * 1024 * 1024 // 100MB
    MaxCPUUsage        = 80.0              // 80%
)

func (s *MenuService) RecommendMenuWithMetrics(ctx context.Context, guestID string) (*MenuRecommendation, error) {
    start := time.Now()
    defer func() {
        duration := time.Since(start)
        if duration > MaxResponseTime {
            s.logger.Warn("slow response time", "duration", duration, "guest_id", guestID)
        }
    }()
    
    // Implementation
    return s.RecommendMenu(ctx, guestID)
}
```

### 2. Caching Standards

```go
// ✅ Good: Intelligent caching for performance
type MenuCache struct {
    redis    *redis.Client
    ttl      time.Duration
    logger   Logger
}

func (c *MenuCache) GetRecommendation(ctx context.Context, guestID string) (*MenuRecommendation, error) {
    key := fmt.Sprintf("menu:recommendation:%s", guestID)
    
    data, err := c.redis.Get(ctx, key).Result()
    if err == redis.Nil {
        return nil, ErrCacheMiss
    } else if err != nil {
        c.logger.Error("cache get failed", "key", key, "error", err)
        return nil, fmt.Errorf("cache get failed: %w", err)
    }
    
    var recommendation MenuRecommendation
    if err := json.Unmarshal([]byte(data), &recommendation); err != nil {
        return nil, fmt.Errorf("failed to unmarshal cached data: %w", err)
    }
    
    return &recommendation, nil
}

func (c *MenuCache) SetRecommendation(ctx context.Context, guestID string, recommendation *MenuRecommendation) error {
    key := fmt.Sprintf("menu:recommendation:%s", guestID)
    
    data, err := json.Marshal(recommendation)
    if err != nil {
        return fmt.Errorf("failed to marshal recommendation: %w", err)
    }
    
    if err := c.redis.Set(ctx, key, data, c.ttl).Err(); err != nil {
        c.logger.Error("cache set failed", "key", key, "error", err)
        return fmt.Errorf("cache set failed: %w", err)
    }
    
    return nil
}
```

## Security Standards

### 1. Input Validation

```go
// ✅ Good: Comprehensive input validation
type MenuValidator struct {
    logger Logger
}

func (v *MenuValidator) ValidateCreateMenuRequest(req CreateMenuRequest) error {
    // Validate required fields
    if req.Name == "" {
        return errors.New("menu name is required")
    }
    
    if req.Price <= 0 {
        return errors.New("menu price must be positive")
    }
    
    // Validate string length
    if len(req.Name) > 100 {
        return errors.New("menu name too long")
    }
    
    if len(req.Description) > 500 {
        return errors.New("menu description too long")
    }
    
    // Validate price range
    if req.Price > 1000 {
        return errors.New("menu price too high")
    }
    
    // Validate category
    validCategories := []string{"appetizer", "main", "dessert", "beverage"}
    if !contains(validCategories, req.Category) {
        return errors.New("invalid menu category")
    }
    
    // Sanitize input
    req.Name = strings.TrimSpace(req.Name)
    req.Description = strings.TrimSpace(req.Description)
    
    return nil
}
```

### 2. Authentication and Authorization

```go
// ✅ Good: Proper authentication and authorization
type AuthMiddleware struct {
    jwtService JWTService
    logger     Logger
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
    return func(c *gin.Context) {
        token := c.GetHeader("Authorization")
        if token == "" {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "authorization token required"})
            c.Abort()
            return
        }
        
        // Remove "Bearer " prefix
        if strings.HasPrefix(token, "Bearer ") {
            token = token[7:]
        }
        
        claims, err := m.jwtService.ValidateToken(token)
        if err != nil {
            m.logger.Error("invalid token", "error", err)
            c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid token"})
            c.Abort()
            return
        }
        
        // Set user context
        c.Set("user_id", claims.UserID)
        c.Set("user_role", claims.Role)
        
        c.Next()
    }
}

func (m *AuthMiddleware) RequireRole(requiredRole string) gin.HandlerFunc {
    return func(c *gin.Context) {
        userRole, exists := c.Get("user_role")
        if !exists {
            c.JSON(http.StatusUnauthorized, gin.H{"error": "user role not found"})
            c.Abort()
            return
        }
        
        if userRole != requiredRole {
            c.JSON(http.StatusForbidden, gin.H{"error": "insufficient permissions"})
            c.Abort()
            return
        }
        
        c.Next()
    }
}
```

## Summary

These development standards ensure that Q-MAW maintains high code quality, follows industry best practices, and remains relevant to the hospitality industry while providing optimal developer experience. The standards cover:

1. **Clean Code Principles** - SOLID principles, clear naming, proper error handling
2. **Architecture** - Layered architecture, dependency injection, configuration management
3. **Hospitality Focus** - Domain-specific types, business logic, industry validation
4. **Developer Optimization** - Performance, memory management, concurrency
5. **Prompt Engineering** - Standardized structure, quality validation
6. **Testing** - Unit tests, integration tests, comprehensive coverage
7. **Documentation** - Code documentation, API documentation, clear examples
8. **Performance** - Response time standards, caching, monitoring
9. **Security** - Input validation, authentication, authorization

These standards ensure that Q-MAW remains a high-quality, maintainable, and industry-relevant solution for hotel management and developer optimization.
