package main

import (
	"context"
	"crypto/subtle"
	"flag"
	"fmt"
	"net/mail"
	"os"
	"strings"
	"time"

	"github.com/azrilpramudia/hidropedia-platform/internal/config"
	"github.com/azrilpramudia/hidropedia-platform/internal/modules/auth"
	"github.com/azrilpramudia/hidropedia-platform/internal/platform/database"
	"golang.org/x/term"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "admin bootstrap:", err)
		os.Exit(1)
	}
}

func run() error {
	name := flag.String("name", "", "administrator display name")
	email := flag.String("email", "", "administrator email address")
	flag.Parse()
	cleanName := strings.TrimSpace(*name)
	cleanEmail := strings.ToLower(strings.TrimSpace(*email))
	parsedEmail, err := mail.ParseAddress(cleanEmail)
	if cleanName == "" || len([]rune(cleanName)) > 120 || err != nil || parsedEmail.Address != cleanEmail {
		return fmt.Errorf("provide a valid -name and -email")
	}

	password, err := readSecret("Administrator password: ")
	if err != nil {
		return err
	}
	defer clear(password)
	confirmation, err := readSecret("Confirm password: ")
	if err != nil {
		return err
	}
	defer clear(confirmation)
	if len(password) != len(confirmation) || subtle.ConstantTimeCompare(password, confirmation) != 1 {
		return fmt.Errorf("passwords do not match")
	}

	appConfig, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	pool, err := database.NewPool(appConfig)
	if err != nil {
		return fmt.Errorf("connect to database: %w", err)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	service := auth.NewService(auth.NewPostgresRepository(pool), appConfig.SessionTTL)
	if err := service.CreateInitialAdmin(ctx, cleanName, cleanEmail, string(password)); err != nil {
		return err
	}
	fmt.Fprintln(os.Stdout, "Initial administrator created.")
	return nil
}

func readSecret(prompt string) ([]byte, error) {
	fmt.Fprint(os.Stderr, prompt)
	secret, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return nil, fmt.Errorf("read password without echo: %w", err)
	}
	return secret, nil
}
