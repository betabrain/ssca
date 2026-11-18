package lib

// Limit is the largest size.
const Limit = 3

// Config is a configuration.
type Config struct {
	Port int
	Host string
}

// Outer embeds a Config, whose fields it promotes.
type Outer struct {
	Config
}

// Default is the default configuration.
func Default() Config { return Config{Host: "localhost"} }
