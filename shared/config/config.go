package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

// LoadEnv loads .env (optional) and sets KEY to environment
func LoadEnv(path string) error {
	_ = godotenv.Load(path)
	return nil
}

// LoadDatabaseYAML reads config/database.yml and returns the values for a given env and service
func LoadDatabaseYAML(cfgPath, env, service string) (map[string]string, error) {
	v := viper.New()
	v.SetConfigFile(cfgPath)
	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	if !v.IsSet(env + "." + service) {
		return nil, fmt.Errorf("db config not found for %s.%s", env, service)
	}

	sub := v.Sub(env + "." + service)
	result := map[string]string{}
	for _, key := range sub.AllKeys() {
		result[key] = os.ExpandEnv(sub.GetString(key))
	}
	return result, nil
}

// BuildPostgresDSN creates an lib/pq style connection string
func BuildPostgresDSN(m map[string]string) string {
	// expected keys: host, port, user, password, dbname, sslmode
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("host=%s ", m["host"]))
	sb.WriteString(fmt.Sprintf("port=%s ", m["port"]))
	sb.WriteString(fmt.Sprintf("user=%s ", m["user"]))
	sb.WriteString(fmt.Sprintf("password=%s ", m["password"]))
	sb.WriteString(fmt.Sprintf("dbname=%s ", m["dbname"]))
	if m["sslmode"] != "" {
		sb.WriteString(fmt.Sprintf("sslmode=%s", m["sslmode"]))
	} else {
		sb.WriteString("sslmode=disable")
	}
	return sb.String()
}
