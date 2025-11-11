package config

import (
	"os"
	"strconv"
)

// Config holds all configuration for the API Gateway
type Config struct {
	Environment    string
	Port           int
	JWTSecret      string
	NATSUrl        string
	RedisAddr      string
	RateLimitPerMinute int

	// Microservice URLs
	PlayerServiceURL     string
	EntityServiceURL     string
	CombatServiceURL     string
	EvolutionServiceURL  string
	BossServiceURL       string
	WorldServiceURL      string
	FactionServiceURL    string
	TradingServiceURL    string
	PvPServiceURL        string
}

// Load loads configuration from environment variables with defaults
func Load() *Config {
	return &Config{
		Environment:          getEnv("ENVIRONMENT", "development"),
		Port:                 getEnvAsInt("PORT", 8000),
		JWTSecret:            getEnv("JWT_SECRET", "change-me-in-production"),
		NATSUrl:              getEnv("NATS_URL", "nats://localhost:4222"),
		RedisAddr:            getEnv("REDIS_ADDR", "localhost:6379"),
		RateLimitPerMinute:   getEnvAsInt("RATE_LIMIT_PER_MINUTE", 60),

		PlayerServiceURL:     getEnv("PLAYER_SERVICE_URL", "http://localhost:8003"),
		EntityServiceURL:     getEnv("ENTITY_SERVICE_URL", "http://localhost:8001"),
		CombatServiceURL:     getEnv("COMBAT_SERVICE_URL", "http://localhost:8002"),
		EvolutionServiceURL:  getEnv("EVOLUTION_SERVICE_URL", "http://localhost:8004"),
		BossServiceURL:       getEnv("BOSS_SERVICE_URL", "http://localhost:8005"),
		WorldServiceURL:      getEnv("WORLD_SERVICE_URL", "http://localhost:8006"),
		FactionServiceURL:    getEnv("FACTION_SERVICE_URL", "http://localhost:8007"),
		TradingServiceURL:    getEnv("TRADING_SERVICE_URL", "http://localhost:8008"),
		PvPServiceURL:        getEnv("PVP_SERVICE_URL", "http://localhost:8009"),
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}
