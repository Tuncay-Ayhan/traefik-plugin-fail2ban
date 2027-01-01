package notifications

type Config struct {
	AllowedTypes []string       `yaml:"allowedTypes"`
	Telegram     TelegramConfig `yaml:"telegram"`
	Webhook      WebhookConfig  `yaml:"webhook"`
	Discord      DiscordConfig  `yaml:"discord"`
	Email        EmailConfig    `yaml:"email"`
}

type TemplateConfig struct {
	Ban    string `yaml:"ban"`
	Unban  string `yaml:"unban"`
	Notice string `yaml:"notice"`
}

type TelegramConfig struct {
	Enabled   bool           `yaml:"enabled"`
	BaseURL   string         `yaml:"baseUrl"`
	BotToken  string         `yaml:"botToken"`
	ChatID    string         `yaml:"chatId"`
	Templates TemplateConfig `yaml:"templates"`
}

type EmailConfig struct {
	Enabled   bool           `yaml:"enabled"`
	Server    string         `yaml:"server"`
	Port      int            `yaml:"port"`
	Username  string         `yaml:"username"`
	Password  string         `yaml:"password"`
	From      string         `yaml:"from"`
	To        string         `yaml:"to"`
	Subject   string         `yaml:"subject"`
	Templates TemplateConfig `yaml:"templates"`

	// TemplateFiles holds the paths of HTML templates. The plugin reads a file
	// for each email, so a change needs no restart.
	TemplateFiles TemplateFilesConfig `yaml:"templateFiles"`

	// Timezone is the IANA name of the time zone of the times in the HTML
	// emails, for example Europe/Amsterdam. When empty, the time zone of the
	// Traefik process is used.
	Timezone string `yaml:"timezone"`
}

// TemplateFilesConfig holds the paths of the HTML templates of the emails.
type TemplateFilesConfig struct {
	Ban   string `yaml:"ban"`
	Unban string `yaml:"unban"`
}

type DiscordConfig struct {
	Enabled    bool   `yaml:"enabled"`
	WebhookURL string `yaml:"webhookUrl"`
	Username   string `yaml:"username"`
	Title      string `yaml:"title"`
	AvatarURL  string `yaml:"avatarUrl"`
}

type WebhookConfig struct {
	Enabled   bool              `yaml:"enabled"`
	URL       string            `yaml:"url"`
	Method    string            `yaml:"method"`
	Headers   map[string]string `yaml:"headers"`
	Templates TemplateConfig    `yaml:"templates"`
}
