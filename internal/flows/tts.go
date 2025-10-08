package flows

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"os"

	"github.com/firebase/genkit/go/ai"
	"github.com/firebase/genkit/go/genkit"
	"google.golang.org/genai"
)

// TTSFlowManager manages text-to-speech flows for hotel operations
type TTSFlowManager struct {
	genkit *genkit.Genkit
}

// NewTTSFlowManager creates a new TTS flow manager
func NewTTSFlowManager(g *genkit.Genkit) *TTSFlowManager {
	return &TTSFlowManager{
		genkit: g,
	}
}

// TTS Input Types
type GuestWelcomeInput struct {
	HotelName   string `json:"hotel_name"`
	GuestName   string `json:"guest_name"`
	RoomNumber  string `json:"room_number"`
	CheckInTime string `json:"check_in_time"`
}

type RoomServiceInput struct {
	RoomNumber    string `json:"room_number"`
	OrderItems    string `json:"order_items"`
	EstimatedTime string `json:"estimated_time"`
}

type EmergencyInput struct {
	EmergencyType string `json:"emergency_type"`
	Message       string `json:"message"`
}

type MultilingualInput struct {
	Message        string `json:"message"`
	TargetLanguage string `json:"target_language"`
}

type VoiceCommandInput struct {
	AudioFilePath string `json:"audio_file_path"`
	GuestID       string `json:"guest_id"`
	RoomNumber    string `json:"room_number"`
}

type VoiceCommandResponse struct {
	Transcription string `json:"transcription"`
	Command       string `json:"command"`
	Processed     bool   `json:"processed"`
}

// SetupTTSFlows defines all TTS-related flows
func (tfm *TTSFlowManager) SetupTTSFlows() {
	// Basic hotel announcement TTS
	genkit.DefineFlow(tfm.genkit, "hotel-announcement-tts", func(ctx context.Context, announcement string) (string, error) {
		resp, err := genkit.Generate(ctx, tfm.genkit,
			ai.WithConfig(&genai.GenerateContentConfig{
				Temperature:        genai.Ptr[float32](1.0),
				ResponseModalities: []string{"AUDIO"},
				SpeechConfig: &genai.SpeechConfig{
					VoiceConfig: &genai.VoiceConfig{
						PrebuiltVoiceConfig: &genai.PrebuiltVoiceConfig{
							VoiceName: "Algenib", // Professional hotel voice
						},
					},
				},
			}),
			ai.WithPrompt(fmt.Sprintf("Announce: %s", announcement)))
		if err != nil {
			return "", fmt.Errorf("failed to generate TTS: %w", err)
		}

		// Return base64 encoded audio
		return resp.Text(), nil
	})

	// Guest welcome message TTS
	genkit.DefineFlow(tfm.genkit, "guest-welcome-tts", func(ctx context.Context, input GuestWelcomeInput) (string, error) {
		welcomeMessage := fmt.Sprintf("Welcome to %s, %s! Your room %s is ready. Check-in time is %s. Enjoy your stay!",
			input.HotelName, input.GuestName, input.RoomNumber, input.CheckInTime)

		resp, err := genkit.Generate(ctx, tfm.genkit,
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
			return "", fmt.Errorf("failed to generate welcome TTS: %w", err)
		}

		return resp.Text(), nil
	})

	// Room service delivery TTS
	genkit.DefineFlow(tfm.genkit, "room-service-tts", func(ctx context.Context, input RoomServiceInput) (string, error) {
		deliveryMessage := fmt.Sprintf("Room service delivery for room %s. Your %s order is ready. Please open the door.",
			input.RoomNumber, input.OrderItems)

		resp, err := genkit.Generate(ctx, tfm.genkit,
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
			return "", fmt.Errorf("failed to generate room service TTS: %w", err)
		}

		return resp.Text(), nil
	})

	// Emergency announcement TTS
	genkit.DefineFlow(tfm.genkit, "emergency-announcement-tts", func(ctx context.Context, input EmergencyInput) (string, error) {
		emergencyMessage := fmt.Sprintf("ATTENTION: %s. Please follow staff instructions. Remain calm and proceed to designated areas.",
			input.EmergencyType)

		resp, err := genkit.Generate(ctx, tfm.genkit,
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
			return "", fmt.Errorf("failed to generate emergency TTS: %w", err)
		}

		return resp.Text(), nil
	})

	// Multilingual TTS for international guests
	genkit.DefineFlow(tfm.genkit, "multilingual-tts", func(ctx context.Context, input MultilingualInput) (string, error) {
		// For now, use the same voice for all languages
		// In production, you would select appropriate voices per language
		voiceName := getVoiceForLanguage(input.TargetLanguage)

		resp, err := genkit.Generate(ctx, tfm.genkit,
			ai.WithConfig(&genai.GenerateContentConfig{
				Temperature:        genai.Ptr[float32](0.8),
				ResponseModalities: []string{"AUDIO"},
				SpeechConfig: &genai.SpeechConfig{
					VoiceConfig: &genai.VoiceConfig{
						PrebuiltVoiceConfig: &genai.PrebuiltVoiceConfig{
							VoiceName: voiceName,
						},
					},
				},
			}),
			ai.WithPrompt(fmt.Sprintf("Say in %s: %s", input.TargetLanguage, input.Message)))
		if err != nil {
			return "", fmt.Errorf("failed to generate multilingual TTS: %w", err)
		}

		return resp.Text(), nil
	})

	// Speech-to-text flow for guest voice requests
	genkit.DefineFlow(tfm.genkit, "guest-voice-request-stt", func(ctx context.Context, audioFilePath string) (string, error) {
		audio, err := os.Open(audioFilePath)
		if err != nil {
			return "", fmt.Errorf("failed to open audio file: %w", err)
		}
		defer audio.Close()

		audioBytes, err := io.ReadAll(audio)
		if err != nil {
			return "", fmt.Errorf("failed to read audio file: %w", err)
		}

		resp, err := genkit.Generate(ctx, tfm.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithMessages(ai.NewUserMessage(
				ai.NewTextPart("Please transcribe this guest request audio accurately:"),
				ai.NewMediaPart("audio/wav", "data:audio/wav;base64,"+base64.StdEncoding.EncodeToString(audioBytes)))),
		)
		if err != nil {
			return "", fmt.Errorf("failed to transcribe audio: %w", err)
		}

		return resp.Text(), nil
	})

	// Voice command processing
	genkit.DefineFlow(tfm.genkit, "voice-command-processing", func(ctx context.Context, input VoiceCommandInput) (VoiceCommandResponse, error) {
		// First transcribe the audio using the STT flow
		audio, err := os.Open(input.AudioFilePath)
		if err != nil {
			return VoiceCommandResponse{}, fmt.Errorf("failed to open audio file: %w", err)
		}
		defer audio.Close()

		audioBytes, err := io.ReadAll(audio)
		if err != nil {
			return VoiceCommandResponse{}, fmt.Errorf("failed to read audio file: %w", err)
		}

		// Transcribe the audio
		resp, err := genkit.Generate(ctx, tfm.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithMessages(ai.NewUserMessage(
				ai.NewTextPart("Please transcribe this guest request audio accurately:"),
				ai.NewMediaPart("audio/wav", "data:audio/wav;base64,"+base64.StdEncoding.EncodeToString(audioBytes)))),
		)
		if err != nil {
			return VoiceCommandResponse{}, fmt.Errorf("failed to transcribe voice command: %w", err)
		}

		transcription := resp.Text()

		// Process the transcribed text for hotel operations
		commandResp, err := genkit.Generate(ctx, tfm.genkit,
			ai.WithModelName("googleai/gemini-2.5-flash"),
			ai.WithPrompt(fmt.Sprintf("You are a hotel AI assistant. Process guest voice commands for room service, concierge services, maintenance requests, or general inquiries.\n\nProcess this hotel guest voice command: %s", transcription)),
		)
		if err != nil {
			return VoiceCommandResponse{}, fmt.Errorf("failed to process voice command: %w", err)
		}

		return VoiceCommandResponse{
			Transcription: transcription,
			Command:       commandResp.Text(),
			Processed:     true,
		}, nil
	})
}

// getVoiceForLanguage returns appropriate voice for language
func getVoiceForLanguage(language string) string {
	voiceMap := map[string]string{
		"en": "Algenib", // English
		"es": "Algenib", // Spanish
		"fr": "Algenib", // French
		"de": "Algenib", // German
		"it": "Algenib", // Italian
		"pt": "Algenib", // Portuguese
		"ja": "Algenib", // Japanese
		"ko": "Algenib", // Korean
		"zh": "Algenib", // Chinese
		"ar": "Algenib", // Arabic
		"id": "Algenib", // Indonesian
	}

	if voice, exists := voiceMap[language]; exists {
		return voice
	}
	return "Algenib" // Default voice
}

// GetOptimalTTSConfig returns optimal TTS configuration for different use cases
func GetOptimalTTSConfig(useCase string) *genai.GenerateContentConfig {
	baseConfig := &genai.GenerateContentConfig{
		ResponseModalities: []string{"AUDIO"},
		SpeechConfig: &genai.SpeechConfig{
			VoiceConfig: &genai.VoiceConfig{
				PrebuiltVoiceConfig: &genai.PrebuiltVoiceConfig{
					VoiceName: "Algenib",
				},
			},
		},
	}

	switch useCase {
	case "emergency":
		baseConfig.Temperature = genai.Ptr[float32](0.5) // More controlled, urgent tone
	case "welcome":
		baseConfig.Temperature = genai.Ptr[float32](0.8) // Warm, friendly tone
	case "announcement":
		baseConfig.Temperature = genai.Ptr[float32](0.7) // Clear, professional tone
	case "menu":
		baseConfig.Temperature = genai.Ptr[float32](0.9) // Engaging, descriptive tone
	default:
		baseConfig.Temperature = genai.Ptr[float32](0.8)
	}

	return baseConfig
}
