package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"github.com/Cloverhound/prompt-tools-cli/internal/appconfig"
	"github.com/Cloverhound/prompt-tools-cli/internal/config"
	"github.com/Cloverhound/prompt-tools-cli/internal/provider"
	_ "github.com/Cloverhound/prompt-tools-cli/internal/stt"
	"github.com/spf13/cobra"
)

var transcribeCmd = &cobra.Command{
	Use:   "transcribe",
	Short: "Transcribe an audio file to text",
	Long: `Transcribe an audio file to text with Google Cloud STT, AssemblyAI or OpenAI.

--model picks the provider's model. AssemblyAI defaults to assemblyai-stt-3-7;
OpenAI defaults to gpt-4o-mini-transcribe (whisper-1 with --timestamps).
Google ignores --model.

--context describes the audio in plain language (for example "IVR prompts for a
bank"). Only AssemblyAI uses it.

--phrases boosts recognition of specific words. AssemblyAI sends them as key
terms (up to 1,000 on assemblyai-stt-3-7, 200 on universal-2), Google as speech
contexts, OpenAI in its prompt.

Language codes such as en-US are sent to AssemblyAI as the base language (en).`,
	Example: `  prompt-tools transcribe --file recording.wav
  prompt-tools transcribe --file recording.wav --provider assemblyai --context "Bank IVR prompts" --phrases "Webex,UCCX"
  prompt-tools transcribe --file recording.wav --provider assemblyai --model universal-2
  prompt-tools transcribe --file recording.wav --provider openai --model gpt-4o-transcribe`,
	RunE: func(cmd *cobra.Command, args []string) error {
		inputFile, _ := cmd.Flags().GetString("file")
		providerName, _ := cmd.Flags().GetString("provider")
		language, _ := cmd.Flags().GetString("language")
		outputFile, _ := cmd.Flags().GetString("output-file")
		timestamps, _ := cmd.Flags().GetBool("timestamps")
		phrases, _ := cmd.Flags().GetString("phrases")
		model, _ := cmd.Flags().GetString("model")
		contextText, _ := cmd.Flags().GetString("context")

		if inputFile == "" {
			return fmt.Errorf("--file is required")
		}

		// Load config for defaults
		cfg, err := appconfig.Load()
		if err != nil {
			return err
		}

		if providerName == "" {
			providerName = cfg.DefaultSTTProvider
			if providerName == "" {
				providerName = "google"
			}
		}

		// Dry-run
		if config.DryRun() {
			fmt.Printf("Would transcribe:\n")
			fmt.Printf("  File: %s\n", inputFile)
			fmt.Printf("  Provider: %s\n", providerName)
			fmt.Printf("  Language: %s\n", language)
			if model != "" {
				fmt.Printf("  Model: %s\n", model)
			}
			if outputFile != "" {
				fmt.Printf("  Output: %s\n", outputFile)
			}
			return nil
		}

		// Resolve auth
		auth, err := resolveAuth(providerName)
		if err != nil {
			return err
		}

		sttProvider, err := provider.NewSTT(providerName, auth)
		if err != nil {
			return err
		}

		// Build request
		req := &provider.STTRequest{
			AudioFile:    inputFile,
			LanguageCode: language,
			Timestamps:   timestamps,
			Model:        model,
			Context:      contextText,
		}
		if phrases != "" {
			req.Phrases = strings.Split(phrases, ",")
		}

		result, err := sttProvider.Transcribe(req)
		if err != nil {
			return err
		}

		// Output
		if timestamps || outputFile != "" {
			data, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				return err
			}
			if outputFile != "" {
				if err := os.WriteFile(outputFile, data, 0644); err != nil {
					return err
				}
				fmt.Fprintf(os.Stderr, "Transcript written to %s\n", outputFile)
			} else {
				fmt.Println(string(data))
			}
		} else {
			if outputFile != "" {
				if err := os.WriteFile(outputFile, []byte(result.Text+"\n"), 0644); err != nil {
					return err
				}
				fmt.Fprintf(os.Stderr, "Transcript written to %s\n", outputFile)
			} else {
				fmt.Println(result.Text)
			}
		}

		return nil
	},
}

func init() {
	transcribeCmd.Flags().String("file", "", "Input audio file (required)")
	transcribeCmd.Flags().String("provider", "", "STT provider (google, assemblyai, openai)")
	transcribeCmd.Flags().String("language", "en-US", "Language hint")
	transcribeCmd.Flags().String("output-file", "", "Output file (default: stdout)")
	transcribeCmd.Flags().Bool("timestamps", false, "Include word-level timestamps")
	transcribeCmd.Flags().String("phrases", "", "Comma-separated boost phrases")
	transcribeCmd.Flags().String("model", "", "Model ID (default: assemblyai-stt-3-7 for AssemblyAI, gpt-4o-mini-transcribe for OpenAI; Google ignores it)")
	transcribeCmd.Flags().String("context", "", "Plain-language description of the audio (AssemblyAI only)")

	rootCmd.AddCommand(transcribeCmd)
}
