package config

import "os"

// Config contiene la configuración de la aplicacin cargada desde
// variables de entorno
type Config struct {
	Port       string
	NodeAPIURL string
}

// Load construye un Config a partir de las variables de entorno.
func Load() Config {
	return Config{
		Port:       getEnv("PORT", "8080"),
		NodeAPIURL: getEnv("NODE_API_URL", "http://localhost:3000"),
	}
}

// metodo para obtener los ENV
func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
