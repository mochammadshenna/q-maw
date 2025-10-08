package audio

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/core/logger"
	"github.com/firebase/genkit/go/genkit"
	"github.com/go-redis/redis/v8"
	"google.golang.org/genai"
)

// AudioManager manages audio file storage and retrieval for TTS operations
type AudioManager struct {
	storagePath string
	genkit      *genkit.Genkit
	cache       *TTSCache
}

// TTSCache provides caching for TTS audio generation
type TTSCache struct {
	redis *redis.Client
	ttl   time.Duration
}

// NewAudioManager creates a new audio manager
func NewAudioManager(storagePath string, g *genkit.Genkit, redisClient *redis.Client) *AudioManager {
	return &AudioManager{
		storagePath: storagePath,
		genkit:      g,
		cache: &TTSCache{
			redis: redisClient,
			ttl:   24 * time.Hour, // Cache TTS audio for 24 hours
		},
	}
}

// SaveTTSAudio saves base64 encoded audio data to file
func (am *AudioManager) SaveTTSAudio(ctx context.Context, audioData string, filename string) error {
	// Decode base64 audio data
	audioBytes, err := base64.StdEncoding.DecodeString(audioData)
	if err != nil {
		return fmt.Errorf("failed to decode audio data: %w", err)
	}

	// Create file path
	filePath := filepath.Join(am.storagePath, filename)

	// Create directory if it doesn't exist
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	// Save audio file
	err = os.WriteFile(filePath, audioBytes, 0644)
	if err != nil {
		return fmt.Errorf("failed to save audio file: %w", err)
	}

	logger.FromContext(ctx).Info("Saved TTS audio to:", "filePath", filePath)
	return nil
}

// GenerateAndSaveTTS generates TTS audio and saves it to file
func (am *AudioManager) GenerateAndSaveTTS(ctx context.Context, text string, filename string, useCase string) error {
	// Check cache first
	cachedAudio, err := am.cache.GetCachedAudio(ctx, text, useCase)
	if err != nil {
		logger.FromContext(ctx).Warn("Cache error:", "error", err)
	} else if cachedAudio != "" {
		// Use cached audio
		return am.SaveTTSAudio(ctx, cachedAudio, filename)
	}

	// Generate new TTS audio using genkit.Generate directly
	audioData, err := genkit.Generate(ctx, am.genkit,
		ai.WithConfig(&genai.GenerateContentConfig{
			Temperature:        genai.Ptr[float32](1.0),
			ResponseModalities: []string{"AUDIO"},
			SpeechConfig: &genai.SpeechConfig{
				VoiceConfig: &genai.VoiceConfig{
					PrebuiltVoiceConfig: &genai.PrebuiltVoiceConfig{
						VoiceName: "Algenib",
					},
				},
			},
		}),
		ai.WithPrompt(fmt.Sprintf("Announce: %s", text)))
	if err != nil {
		return fmt.Errorf("failed to generate TTS: %w", err)
	}

	// Cache the generated audio
	if err := am.cache.SetCachedAudio(ctx, text, useCase, audioData.Text()); err != nil {
		logger.FromContext(ctx).Warn("Failed to cache audio:", "error", err)
	}

	// Save audio file
	return am.SaveTTSAudio(ctx, audioData.Text(), filename)
}

// GetCachedAudio retrieves cached TTS audio
func (tc *TTSCache) GetCachedAudio(ctx context.Context, text string, voice string) (string, error) {
	key := fmt.Sprintf("tts:%s:%s", voice, hashText(text))
	data, err := tc.redis.Get(ctx, key).Result()
	if err == redis.Nil {
		return "", nil // Cache miss
	} else if err != nil {
		return "", err
	}

	return data, nil
}

// SetCachedAudio caches TTS audio data
func (tc *TTSCache) SetCachedAudio(ctx context.Context, text string, voice string, audioData string) error {
	key := fmt.Sprintf("tts:%s:%s", voice, hashText(text))
	return tc.redis.Set(ctx, key, audioData, tc.ttl).Err()
}

// hashText creates a hash of the text for cache key
func hashText(text string) string {
	hash := sha256.Sum256([]byte(text))
	return hex.EncodeToString(hash[:])
}

// AudioPlaybackManager manages audio playback for hotel operations
type AudioPlaybackManager struct {
	audioManager *AudioManager
	genkit       *genkit.Genkit
}

// NewAudioPlaybackManager creates a new audio playback manager
func NewAudioPlaybackManager(audioManager *AudioManager, g *genkit.Genkit) *AudioPlaybackManager {
	return &AudioPlaybackManager{
		audioManager: audioManager,
		genkit:       g,
	}
}

// PlayAnnouncement generates and plays audio announcement
func (apm *AudioPlaybackManager) PlayAnnouncement(ctx context.Context, announcement string, targetRooms []string) error {
	// Generate TTS audio
	filename := fmt.Sprintf("announcement_%d.wav", time.Now().Unix())
	err := apm.audioManager.GenerateAndSaveTTS(ctx, announcement, filename, "announcement")
	if err != nil {
		return fmt.Errorf("failed to generate announcement audio: %w", err)
	}

	// Broadcast to target rooms
	for _, room := range targetRooms {
		err := apm.broadcastToRoom(ctx, room, filename)
		if err != nil {
			logger.FromContext(ctx).Warn("Failed to broadcast to room %s:", "room", room, "error", err)
		}
	}

	return nil
}

// PlayWelcomeMessage generates and plays welcome message
func (apm *AudioPlaybackManager) PlayWelcomeMessage(ctx context.Context, hotelName, guestName, roomNumber, checkInTime string, targetRoom string) error {
	// Generate welcome message
	welcomeMessage := fmt.Sprintf("Welcome to %s, %s! Your room %s is ready. Check-in time is %s. Enjoy your stay!",
		hotelName, guestName, roomNumber, checkInTime)

	// Generate TTS audio
	audioData, err := genkit.Generate(ctx, apm.genkit,
		ai.WithConfig(&genai.GenerateContentConfig{
			Temperature:        genai.Ptr[float32](0.8),
			ResponseModalities: []string{"AUDIO"},
			SpeechConfig: &genai.SpeechConfig{
				VoiceConfig: &genai.VoiceConfig{
					PrebuiltVoiceConfig: &genai.PrebuiltVoiceConfig{
						VoiceName: "Algenib",
					},
				},
			},
		}),
		ai.WithPrompt(fmt.Sprintf("Say warmly and professionally: %s", welcomeMessage)))
	if err != nil {
		return fmt.Errorf("failed to generate welcome TTS: %w", err)
	}

	// Save audio file
	filename := fmt.Sprintf("welcome_%s_%d.wav", roomNumber, time.Now().Unix())
	err = apm.audioManager.SaveTTSAudio(ctx, audioData.Text(), filename)
	if err != nil {
		return fmt.Errorf("failed to save welcome audio: %w", err)
	}

	// Broadcast to target room
	return apm.broadcastToRoom(ctx, targetRoom, filename)
}

// PlayRoomServiceDelivery generates and plays room service delivery message
func (apm *AudioPlaybackManager) PlayRoomServiceDelivery(ctx context.Context, roomNumber, orderItems, estimatedTime string) error {
	// Generate room service message
	deliveryMessage := fmt.Sprintf("Room service delivery for room %s. Your %s order is ready. Please open the door.",
		roomNumber, orderItems)

	// Generate TTS audio
	audioData, err := genkit.Generate(ctx, apm.genkit,
		ai.WithConfig(&genai.GenerateContentConfig{
			Temperature:        genai.Ptr[float32](0.7),
			ResponseModalities: []string{"AUDIO"},
			SpeechConfig: &genai.SpeechConfig{
				VoiceConfig: &genai.VoiceConfig{
					PrebuiltVoiceConfig: &genai.PrebuiltVoiceConfig{
						VoiceName: "Algenib",
					},
				},
			},
		}),
		ai.WithPrompt(fmt.Sprintf("Announce clearly: %s", deliveryMessage)))
	if err != nil {
		return fmt.Errorf("failed to generate room service TTS: %w", err)
	}

	// Save audio file
	filename := fmt.Sprintf("room_service_%s_%d.wav", roomNumber, time.Now().Unix())
	err = apm.audioManager.SaveTTSAudio(ctx, audioData.Text(), filename)
	if err != nil {
		return fmt.Errorf("failed to save room service audio: %w", err)
	}

	// Broadcast to target room
	return apm.broadcastToRoom(ctx, roomNumber, filename)
}

// PlayEmergencyAnnouncement generates and plays emergency announcement
func (apm *AudioPlaybackManager) PlayEmergencyAnnouncement(ctx context.Context, emergencyType, message string, targetRooms []string) error {
	// Generate emergency message
	emergencyMessage := fmt.Sprintf("ATTENTION: %s. Please follow staff instructions. Remain calm and proceed to designated areas.",
		emergencyType)

	// Generate TTS audio
	audioData, err := genkit.Generate(ctx, apm.genkit,
		ai.WithConfig(&genai.GenerateContentConfig{
			Temperature:        genai.Ptr[float32](0.5),
			ResponseModalities: []string{"AUDIO"},
			SpeechConfig: &genai.SpeechConfig{
				VoiceConfig: &genai.VoiceConfig{
					PrebuiltVoiceConfig: &genai.PrebuiltVoiceConfig{
						VoiceName: "Algenib",
					},
				},
			},
		}),
		ai.WithPrompt(fmt.Sprintf("Announce urgently and clearly: %s", emergencyMessage)))
	if err != nil {
		return fmt.Errorf("failed to generate emergency TTS: %w", err)
	}

	// Save audio file
	filename := fmt.Sprintf("emergency_%d.wav", time.Now().Unix())
	err = apm.audioManager.SaveTTSAudio(ctx, audioData.Text(), filename)
	if err != nil {
		return fmt.Errorf("failed to save emergency audio: %w", err)
	}

	// Broadcast to all target rooms
	for _, room := range targetRooms {
		err := apm.broadcastToRoom(ctx, room, filename)
		if err != nil {
			logger.FromContext(ctx).Warn("Failed to broadcast emergency to room %s: %v", room, err)
		}
	}

	return nil
}

// broadcastToRoom broadcasts audio to specific room
func (apm *AudioPlaybackManager) broadcastToRoom(ctx context.Context, roomNumber string, audioFilename string) error {
	// Implementation would depend on hotel's audio system
	// This could integrate with room speakers, TVs, or mobile apps
	logger.FromContext(ctx).Info("Broadcasting %s to room %s", audioFilename, roomNumber)

	// In a real implementation, this would:
	// 1. Send audio file to room's audio system
	// 2. Trigger playback on room speakers/TV
	// 3. Send notification to guest's mobile app
	// 4. Log the broadcast for audit purposes

	return nil
}

// CleanupOldAudioFiles removes old audio files to manage storage
func (am *AudioManager) CleanupOldAudioFiles(ctx context.Context, maxAge time.Duration) error {
	files, err := os.ReadDir(am.storagePath)
	if err != nil {
		return fmt.Errorf("failed to read storage directory: %w", err)
	}

	cutoffTime := time.Now().Add(-maxAge)
	removedCount := 0

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		info, err := file.Info()
		if err != nil {
			logger.FromContext(ctx).Warn("Failed to get file info for %s: %v", file.Name(), err)
			continue
		}

		if info.ModTime().Before(cutoffTime) {
			filePath := filepath.Join(am.storagePath, file.Name())
			err := os.Remove(filePath)
			if err != nil {
				logger.FromContext(ctx).Warn("Failed to remove old audio file %s: %v", filePath, err)
			} else {
				removedCount++
			}
		}
	}

	logger.FromContext(ctx).Info("Cleaned up old audio files", "removedCount", removedCount)
	return nil
}

// GetAudioFileInfo returns information about an audio file
func (am *AudioManager) GetAudioFileInfo(filename string) (os.FileInfo, error) {
	filePath := filepath.Join(am.storagePath, filename)
	return os.Stat(filePath)
}

// ListAudioFiles returns list of audio files in storage
func (am *AudioManager) ListAudioFiles() ([]string, error) {
	files, err := os.ReadDir(am.storagePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read storage directory: %w", err)
	}

	var audioFiles []string
	for _, file := range files {
		if !file.IsDir() {
			audioFiles = append(audioFiles, file.Name())
		}
	}

	return audioFiles, nil
}
