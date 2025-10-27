package config

import "os"

type Config struct {
    DatabaseURL string
}

func Load() Config {
    // TODO: For production, prefer environment or secret managers over local files.
    return Config{
        DatabaseURL: os.Getenv("DATABASE_URL"), // [url]
    }
}
