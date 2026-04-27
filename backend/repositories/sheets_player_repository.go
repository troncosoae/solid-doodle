package repositories

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/api/option"
	"google.golang.org/api/sheets/v4"

	"solid-doodle/backend/models"
)

type SheetsPlayerRepository struct {
	service       *sheets.Service
	spreadsheetID string
	sheetTab      string
}

func NewSheetsPlayerRepository(apiKey, spreadsheetID, sheetTab string) (*SheetsPlayerRepository, error) {
	svc, err := sheets.NewService(context.Background(), option.WithAPIKey(apiKey))
	if err != nil {
		return nil, fmt.Errorf("failed to create sheets service: %w", err)
	}
	return &SheetsPlayerRepository{
		service:       svc,
		spreadsheetID: spreadsheetID,
		sheetTab:      sheetTab,
	}, nil
}

func (r *SheetsPlayerRepository) GetAll() ([]models.Player, error) {
	rangeStr := "'" + r.sheetTab + "'!B8:C1000"
	resp, err := r.service.Spreadsheets.Values.Get(r.spreadsheetID, rangeStr).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to read sheet: %w", err)
	}

	cellStr := func(row []interface{}, col int) string {
		if col < len(row) {
			return strings.TrimSpace(fmt.Sprintf("%v", row[col]))
		}
		return ""
	}

	var players []models.Player
	for i, row := range resp.Values {
		first := cellStr(row, 0)
		last := cellStr(row, 1)

		if first == "" && last == "" {
			break
		}

		players = append(players, models.Player{
			ID:   strconv.Itoa(i + 1),
			Name: strings.TrimSpace(first + " " + last),
		})
	}
	return players, nil
}

func (r *SheetsPlayerRepository) GetByID(id string) (*models.Player, error) {
	players, err := r.GetAll()
	if err != nil {
		return nil, err
	}
	for _, p := range players {
		if p.ID == id {
			return &p, nil
		}
	}
	return nil, fmt.Errorf("player %s not found", id)
}
