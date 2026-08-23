package main

import (
	"log"
	"os"

	"ne/discreminder/pkg/app/bot"
	"ne/discreminder/pkg/connections"

	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	token := os.Getenv("DISCORD_TOKEN")
	if token == "" {
		log.Fatal("DISCORD_TOKEN is required")
	}

	dg, err := connections.NewDiscordSession(token)
	if err != nil {
		log.Fatalf("Failed to create Discord session: %v", err)
	}

	if err := dg.Open(); err != nil {
		log.Fatalf("Failed to open Discord connection: %v", err)
	}
	defer dg.Close()

	log.Printf("Authorized as user: %v#%v", dg.State.User.Username, dg.State.User.Discriminator)

	log.Println("Registering slash commands globally...")
	specs := bot.GetCommandSpecs()

	// Create global commands
	createdCommands, err := dg.ApplicationCommandBulkOverwrite(dg.State.User.ID, "", specs)
	if err != nil {
		log.Fatalf("Failed to bulk overwrite commands: %v", err)
	}

	// Remove commands that are not in the specs (not tested much)
	namesSet := make(map[string]struct{}, len(createdCommands))
	for _, command := range specs {
		namesSet[command.Name] = struct{}{}
	}
	cmds, err := dg.ApplicationCommands(dg.State.User.ID, "")
	if err != nil {
		log.Fatalf("Failed to get current commands: %v", err)
	}
	for _, cmd := range cmds {
		if _, ok := namesSet[cmd.Name]; !ok {
			log.Printf("Deleting out of spec command %s (ID: %s)", cmd.Name, cmd.ID)
			if err := dg.ApplicationCommandDelete(dg.State.User.ID, "", cmd.ID); err != nil {
				log.Fatalf("Failed to delete command %s: %v", cmd.Name, err)
			}
		}
	}

	log.Println("Successfully registered commands. Note: Global commands can take up to an hour to propagate.")
}
