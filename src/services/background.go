package services

import (
	"context"
	"gofiber-mongo-app/src/module/user"
	"gofiber-mongo-app/src/utils"
	"time"
)

// StartUserCountLogger starts a background goroutine that logs user count every 10 seconds
func StartUserCountLogger() {
	go func() {
		userRepo := user.NewUserRepository()
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()

		utils.Info("🔄 Background user count logger started")

		for {
			select {
			case <-ticker.C:
				ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
				count, err := userRepo.Count(ctx)
				cancel()

				if err != nil {
					utils.Error("Failed to get user count: %v", err)
				} else {
					utils.Info("📊 Current user count: %d", count)
				}
			}
		}
	}()
}
