package config

import (
	"os"
	"strconv"
)

type Config struct {
	// Server config
	ServerPort int
	ServerHost string

	// Database
	DBHost     string
	DBPort     int
	DBUser     string
	DBPassword string
	DBName     string

	// Redis
	RedisHost string
	RedisPort int

	// Lightning Network
	LNDHost     string
	LNDPort     int
	LNDMacaroon string // Path to admin.macaroon
	LNDTLSCert  string // Path to tls.cert
	Network     string // "mainnet", "testnet3", "regtest"

	// Service Config
	ServiceFeePercent     float64 // Percentage fee (1.0 = 1%)
	HTLCTimeoutMinutes    int     // HTLC expiry in minutes
	EcoCashTimeoutMinutes int     // Fiat payment timeout
	CashMeetingHours      int     // Cash meeting confirmation timeout

	// EcoCash Gateway
	EcoCashAPIURL string
	EcoCashAPIKey string

	// Keys
	EscrowKeyPath string // Path to escrow preimage key storage
}

func LoadConfig() *Config {
	return &Config{
		ServerPort:            getEnvInt("SERVER_PORT", 8080),
		ServerHost:            getEnv("SERVER_HOST", "0.0.0.0"),
		DBHost:                getEnv("DB_HOST", "localhost"),
		DBPort:                getEnvInt("DB_PORT", 5432),
		DBUser:                getEnv("DB_USER", "postgres"),
		DBPassword:            getEnv("DB_PASSWORD", "password"),
		DBName:                getEnv("DB_NAME", "escrow_db"),
		RedisHost:             getEnv("REDIS_HOST", "localhost"),
		RedisPort:             getEnvInt("REDIS_PORT", 6379),
		LNDHost:               getEnv("LND_HOST", "localhost"),
		LNDPort:               getEnvInt("LND_PORT", 10009),
		LNDMacaroon:           getEnv("LND_MACAROON", "~/.lnd/data/chain/bitcoin/mainnet/admin.macaroon"),
		LNDTLSCert:            getEnv("LND_TLS_CERT", "~/.lnd/tls.cert"),
		Network:               getEnv("BITCOIN_NETWORK", "testnet3"),
		ServiceFeePercent:     getEnvFloat("SERVICE_FEE_PERCENT", 1.0),
		HTLCTimeoutMinutes:    getEnvInt("HTLC_TIMEOUT_MINUTES", 30),
		EcoCashTimeoutMinutes: getEnvInt("ECOCASH_TIMEOUT_MINUTES", 30),
		CashMeetingHours:      getEnvInt("CASH_MEETING_HOURS", 2),
		EcoCashAPIURL:         getEnv("ECOCASH_API_URL", ""),
		EcoCashAPIKey:         getEnv("ECOCASH_API_KEY", ""),
		EscrowKeyPath:         getEnv("ESCROW_KEY_PATH", "./keys/escrow_preimage.key"),
	}
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	valStr := getEnv(key, "")
	if val, err := strconv.Atoi(valStr); err == nil {
		return val
	}
	return defaultVal
}

func getEnvFloat(key string, defaultVal float64) float64 {
	valStr := getEnv(key, "")
	if val, err := strconv.ParseFloat(valStr, 64); err == nil {
		return val
	}
	return defaultVal
}
