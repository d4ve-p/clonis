package gdrive

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"github.com/d4ve-p/clonis/internal/database"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
	"google.golang.org/api/option"
)

type Service struct {
	store  *database.Store
	config *oauth2.Config
}

var (
	service   *Service
	serviceMu sync.Mutex
)

func Get(store *database.Store) *Service {
	serviceMu.Lock()
	defer serviceMu.Unlock()

	if service != nil {
		return service
	}

	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	appURL := os.Getenv("APP_URL")

	if appURL == "" {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8080"
		}
		appURL = fmt.Sprintf("http://localhost:%s", port)
	}
	appURL = strings.TrimRight(appURL, "/")

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  appURL + "/drive/callback",
		Scopes: []string{
			drive.DriveFileScope,
			drive.DriveMetadataScope,
		},
		Endpoint: google.Endpoint,
	}

	service = &Service{
		store:  store,
		config: config,
	}

	return service
}

func (s *Service) GetAuthURL() string {
	return s.config.AuthCodeURL("state-token", oauth2.AccessTypeOffline, oauth2.ApprovalForce)
}

func (s *Service) HandleCallback(ctx context.Context, code string) error {
	token, err := s.config.Exchange(ctx, code)
	if err != nil {
		return fmt.Errorf("failed to exchange token: %w", err)
	}

	tokenJSON, err := json.Marshal(token)
	if err != nil {
		return err
	}

	return s.store.UpdateSetting("gdrive_token", string(tokenJSON))
}

type savingTokenSource struct {
	base    oauth2.TokenSource
	store   *database.Store
	mu      sync.Mutex
	current string
}

func (ts *savingTokenSource) Token() (*oauth2.Token, error) {
	tok, err := ts.base.Token()
	if err != nil {
		return nil, err
	}

	ts.mu.Lock()
	defer ts.mu.Unlock()
	if tok.AccessToken != ts.current {
		if b, marshalErr := json.Marshal(tok); marshalErr == nil {
			if saveErr := ts.store.UpdateSetting("gdrive_token", string(b)); saveErr != nil {
				log.Printf("Warning: failed to persist refreshed Google Drive token: %v", saveErr)
			} else {
				ts.current = tok.AccessToken
			}
		}
	}
	return tok, nil
}

func (s *Service) GetClient(ctx context.Context) (*drive.Service, error) {
	settings, err := s.store.GetSettings()
	if err != nil {
		return nil, err
	}

	tokenStr, ok := settings["gdrive_token"]
	if !ok || tokenStr == "" {
		return nil, errors.New("No google drive token found")
	}

	var token oauth2.Token
	if err := json.Unmarshal([]byte(tokenStr), &token); err != nil {
		return nil, fmt.Errorf("Invalid token format: %w", err)
	}

	baseSource := s.config.TokenSource(ctx, &token)
	tokenSource := oauth2.ReuseTokenSource(&token, &savingTokenSource{
		base:    baseSource,
		store:   s.store,
		current: token.AccessToken,
	})

	srv, err := drive.NewService(ctx, option.WithTokenSource(tokenSource))
	if err != nil {
		return nil, err
	}

	return srv, nil
}

func (s *Service) IsConnected() bool {
	settings, err := s.store.GetSettings()
	if err != nil {
		return false
	}

	token, ok := settings["gdrive_token"]
	return ok && token != ""
}

