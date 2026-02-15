package user

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/satsinaction/escrow-platform/pkg/models"
	"gorm.io/gorm"
)

// Service handles user operations
type Service struct {
	db *gorm.DB
}

// NewUserService creates a new user service
func NewUserService(db *gorm.DB) *Service {
	return &Service{db: db}
}

// GetOrCreateUser retrieves or creates a user by Telegram ID
func (s *Service) GetOrCreateUser(ctx context.Context, telegramID, displayName string) (*models.User, error) {
	user := &models.User{}

	// Try to find existing user
	if err := s.db.Where("telegram_id = ?", telegramID).First(user).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			// Create new user
			newUser := models.NewUser(telegramID, displayName)
			if err := s.db.Create(newUser).Error; err != nil {
				return nil, fmt.Errorf("failed to create user: %w", err)
			}
			log.Printf("New user created: %s (%s)", telegramID, displayName)
			return newUser, nil
		}
		return nil, fmt.Errorf("failed to query user: %w", err)
	}

	return user, nil
}

// GetUser retrieves a user by ID
func (s *Service) GetUser(ctx context.Context, userID string) (*models.User, error) {
	user := &models.User{}

	if err := s.db.First(user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return user, nil
}

// UpdateProfile updates user profile information
func (s *Service) UpdateProfile(ctx context.Context, userID string, updates map[string]interface{}) (*models.User, error) {
	user := &models.User{}

	if err := s.db.First(user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Whitelist updatable fields
	allowedFields := map[string]bool{
		"display_name":   true,
		"profile_pic_url": true,
		"ecocash_phone":  true,
		"preferred_zone": true,
		"ln_pubkey":      true,
	}

	safeUpdates := make(map[string]interface{})
	for key, val := range updates {
		if allowedFields[key] {
			safeUpdates[key] = val
		}
	}

	safeUpdates["updated_at"] = time.Now()

	if err := s.db.Model(user).Updates(safeUpdates).Error; err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	log.Printf("User profile updated: %s", userID)

	return user, nil
}

// GetPublicProfile returns sanitized user info for display
func (s *Service) GetPublicProfile(ctx context.Context, userID string) (map[string]interface{}, error) {
	user := &models.User{}

	if err := s.db.First(user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Return only public-safe fields
	return map[string]interface{}{
		"id":              user.ID,
		"display_name":    user.DisplayName,
		"profile_pic_url": user.ProfilePicURL,
		"trade_count":     user.TradeCount,
		"success_rate":    user.SuccessRate,
		"trust_level":     user.TrustLevel,
		"preferred_zone":  user.PreferredZone,
		"last_active":     user.LastActiveTime,
	}, nil
}

// GetReputation returns detailed reputation metrics
func (s *Service) GetReputation(ctx context.Context, userID string) (map[string]interface{}, error) {
	user := &models.User{}

	if err := s.db.First(user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	return map[string]interface{}{
		"user_id":      user.ID,
		"trade_count":  user.TradeCount,
		"success_count": user.SuccessCount,
		"dispute_count": user.DisputeCount,
		"success_rate": user.SuccessRate,
		"trust_level":  user.TrustLevel,
		"is_active":    user.IsActive,
		"is_banned":    user.IsBanned,
		"ban_reason":   user.BanReason,
	}, nil
}

// SearchUsers finds users by display name or Telegram ID
func (s *Service) SearchUsers(ctx context.Context, query string, limit int) ([]*models.User, error) {
	users := []*models.User{}

	if err := s.db.Where("display_name ILIKE ? OR telegram_id LIKE ?", "%"+query+"%", "%"+query+"%").
		Where("is_active = ? AND is_banned = ?", true, false).
		Limit(limit).
		Order("success_rate DESC").
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	return users, nil
}

// GetTopTraders returns highest-reputation traders
func (s *Service) GetTopTraders(ctx context.Context, limit int) ([]*models.User, error) {
	users := []*models.User{}

	if err := s.db.Where("is_active = ? AND is_banned = ? AND trade_count > ?", true, false, 0).
		Order("trust_level DESC, success_rate DESC").
		Limit(limit).
		Find(&users).Error; err != nil {
		return nil, fmt.Errorf("failed to get top traders: %w", err)
	}

	return users, nil
}

// BanUser bans a user for rule violations
func (s *Service) BanUser(ctx context.Context, userID, reason string) (*models.User, error) {
	user := &models.User{}

	if err := s.db.First(user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	user.IsBanned = true
	user.BanReason = reason
	user.IsActive = false

	if err := s.db.Save(user).Error; err != nil {
		return nil, fmt.Errorf("failed to ban user: %w", err)
	}

	log.Printf("User banned: %s, reason: %s", userID, reason)

	return user, nil
}

// UnbanUser removes ban from a user
func (s *Service) UnbanUser(ctx context.Context, userID string) (*models.User, error) {
	user := &models.User{}

	if err := s.db.First(user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	user.IsBanned = false
	user.BanReason = ""
	user.IsActive = true

	if err := s.db.Save(user).Error; err != nil {
		return nil, fmt.Errorf("failed to unban user: %w", err)
	}

	log.Printf("User unbanned: %s", userID)

	return user, nil
}

// UpdateLastActive records user activity timestamp
func (s *Service) UpdateLastActive(ctx context.Context, userID string) error {
	if err := s.db.Model(&models.User{}).Where("id = ?", userID).Update("last_active_time", time.Now()).Error; err != nil {
		return fmt.Errorf("failed to update activity: %w", err)
	}

	return nil
}

// GetUserStats returns detailed user statistics
func (s *Service) GetUserStats(ctx context.Context, userID string) (map[string]interface{}, error) {
	user := &models.User{}
	var openTrades, settledTrades, disputeTrades int64

	if err := s.db.First(user, "id = ?", userID).Error; err != nil {
		return nil, fmt.Errorf("user not found: %w", err)
	}

	// Get trade counts by status
	s.db.Model(&models.Trade{}).
		Where("(buyer_id = ? OR seller_id = ?) AND status = ?", userID, userID, "open").
		Count(&openTrades)

	s.db.Model(&models.Trade{}).
		Where("(buyer_id = ? OR seller_id = ?) AND status = ?", userID, userID, "settled").
		Count(&settledTrades)

	s.db.Model(&models.Trade{}).
		Where("(buyer_id = ? OR seller_id = ?) AND status = ?", userID, userID, "disputed").
		Count(&disputeTrades)

	return map[string]interface{}{
		"user_id":         user.ID,
		"display_name":    user.DisplayName,
		"trust_level":     user.TrustLevel,
		"total_trades":    user.TradeCount,
		"success_count":   user.SuccessCount,
		"dispute_count":   user.DisputeCount,
		"success_rate":    user.SuccessRate,
		"open_trades":     openTrades,
		"settled_trades":  settledTrades,
		"disputed_trades": disputeTrades,
		"member_since":    user.CreatedAt,
		"last_active":     user.LastActiveTime,
	}, nil
}
