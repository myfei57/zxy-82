package config

type Config struct {
	Addr    string
	DataDir string
	WebDir  string
}

func Default() Config {
	return Config{
		Addr:    "127.0.0.1:8080",
		DataDir: "tankfarm-data",
		WebDir:  "web",
	}
}

func (c Config) WithAddr(addr string) Config {
	c.Addr = addr
	return c
}

func (c Config) WithDataDir(dir string) Config {
	c.DataDir = dir
	return c
}
