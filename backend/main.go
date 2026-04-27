package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"solid-doodle/backend/models"
	"solid-doodle/backend/repositories"
)

type HelloOutput struct {
	Body struct {
		Message string `json:"message"`
	}
}

type PlayersOutput struct {
	Body struct {
		Players []models.Player `json:"players"`
	}
}

type PlayerOutput struct {
	Body models.Player
}

type PlayerInput struct {
	ID string `path:"id"`
}

func registerPlayerRoutes(api huma.API, repo repositories.PlayerRepository) {
	huma.Register(api, huma.Operation{
		OperationID: "get-players",
		Method:      http.MethodGet,
		Path:        "/api/players",
		Summary:     "Get all players",
	}, func(ctx context.Context, input *struct{}) (*PlayersOutput, error) {
		players, err := repo.GetAll()
		if err != nil {
			return nil, err
		}
		resp := &PlayersOutput{}
		resp.Body.Players = players
		return resp, nil
	})

	huma.Register(api, huma.Operation{
		OperationID: "get-player",
		Method:      http.MethodGet,
		Path:        "/api/players/{id}",
		Summary:     "Get player by ID",
	}, func(ctx context.Context, input *PlayerInput) (*PlayerOutput, error) {
		player, err := repo.GetByID(input.ID)
		if err != nil {
			return nil, huma.Error404NotFound(err.Error())
		}
		resp := &PlayerOutput{}
		resp.Body = *player
		return resp, nil
	})
}

func main() {
	// Try project root first (local dev from backend/), then current dir (fallback)
	if err := godotenv.Load("../.env"); err != nil {
		godotenv.Load(".env")
	}

	apiKey := os.Getenv("GOOGLE_API_KEY")
	spreadsheetID := os.Getenv("MVP_SPREADSHEET_ID")
	sheetTab := os.Getenv("MVP_SPREADSHEET_TAB")

	playerRepo, err := repositories.NewSheetsPlayerRepository(apiKey, spreadsheetID, sheetTab)
	if err != nil {
		log.Fatalf("failed to initialize player repository: %v", err)
	}

	router := chi.NewMux()
	api := humachi.New(router, huma.DefaultConfig("Team Admin API", "1.0.0"))

	huma.Register(api, huma.Operation{
		OperationID: "get-hello",
		Method:      http.MethodGet,
		Path:        "/api/hello",
		Summary:     "Hello World",
	}, func(ctx context.Context, input *struct{}) (*HelloOutput, error) {
		resp := &HelloOutput{}
		resp.Body.Message = "Hello from backend"
		return resp, nil
	})

	registerPlayerRoutes(api, playerRepo)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", router)
}
