package main

import (
	"context"
	"fmt"
	"time"
)

func Migrate(ctx context.Context, records []string) {
	for _, user := range records {
		select {
		case <-ctx.Done():
			fmt.Print("Got the signal shutting down\n")
			return
		default:
			fmt.Printf("Migrating %s\n", user)
			time.Sleep(time.Second * time.Duration(1))
			fmt.Printf("Migrated %s\n", user)
		}
	}

}

func main() {

	ctx, cancel := context.WithTimeout(context.Background(), 4552*time.Millisecond)
	defer cancel()

	records := []string{"User1", "User2", "User3", "User4", "User5", "User6"}

	Migrate(ctx, records)

	fmt.Print("Migration complete")

}
