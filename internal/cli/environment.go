package cli

import (
	"errors"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/open-quant-cn/go-tushare/tushare"
)

func credentials() (tushare.ClientConfig, error) {
	const key = "TUSHARE_TOKEN"
	const address = "TUSHARE_ENDPOINT"
	var cfg tushare.ClientConfig
	var supplied, custom bool
	cfg.Token, supplied = os.LookupEnv(key)
	cfg.Endpoint, custom = os.LookupEnv(address)
	// A local file must never redirect a token inherited from the shell.
	if !supplied {
		vars, err := godotenv.Read(".env")
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return cfg, errors.New("check .env permissions and syntax")
		}
		cfg.Token = vars[key]
		if !custom {
			cfg.Endpoint = vars[address]
		}
	}
	cfg.Token = strings.TrimSpace(cfg.Token)
	if cfg.Token == "" || cfg.Token == "your_token_here" {
		return cfg, errors.New("set TUSHARE_TOKEN in the environment or .env to a valid token")
	}
	if cfg.Endpoint != "" {
		u, err := url.Parse(cfg.Endpoint)
		if err != nil || u.Hostname() == "" || (u.Scheme != "https" && u.Scheme != "http") {
			return cfg, errors.New("set TUSHARE_ENDPOINT to an HTTP or HTTPS URL with a host")
		}
	}
	return cfg, nil
}
