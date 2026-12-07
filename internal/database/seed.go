package database

import (
	"context"
	"net/http"

	"github.com/rbrick/aoc-runner/internal/model"
	"github.com/rbrick/aoc-runner/internal/puzzle"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func Seed(ctx context.Context, db *gorm.DB) error {
	fetcher := puzzle.NewEventFetcher(http.DefaultClient)

	events, err := fetcher.Fetch(ctx, true)
	if err != nil {
		return err
	}

	return storeEvents(ctx, db, events)
}

func StoreEventDays(ctx context.Context, db *gorm.DB, year string, days []puzzle.Day) error {
	return storeEvents(ctx, db, []puzzle.Event{{Year: year, Days: days}})
}

func storeEvents(ctx context.Context, db *gorm.DB, events []puzzle.Event) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, event := range events {
			dbEvent := model.Event{Year: event.Year}

			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "year"}},
				DoNothing: true,
			}).Create(&dbEvent).Error; err != nil {
				return err
			}

			if len(event.Days) == 0 {
				continue
			}

			if err := tx.Where("year = ?", event.Year).First(&dbEvent).Error; err != nil {
				return err
			}

			puzzles := make([]model.Puzzle, 0, len(event.Days))
			for _, day := range event.Days {
				puzzles = append(puzzles, model.Puzzle{
					EventID: dbEvent.ID,
					Day:     day.Day,
					Status:  model.StatusIncomplete,
				})
			}

			if err := tx.Clauses(clause.OnConflict{
				Columns:   []clause.Column{{Name: "event_id"}, {Name: "day"}},
				DoNothing: true,
			}).Create(&puzzles).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
