package adapters

type ItemsSkinport struct {
	BaseUrl        string
	ApiVersionPath string
	// todo RateLimit int
	// todo RateLimitSec int (60 * 5 - in min)
}

const acceptEncodingHeader = "br"
