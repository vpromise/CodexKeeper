package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"cpa-usage-keeper/internal/cpa"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

const (
	DefaultTimeZone                = "Asia/Shanghai"
	publicLoginPasswordPlaceholder = "replace-with-your-login-password"
	RedisQueueBatchSizeDefault     = 10000
	MetadataSyncIntervalDefault    = 30 * time.Second
	QuotaRefreshWorkerLimitDefault = 10
	QuotaRefreshWorkerLimitMax     = 100
)

var (
	DefaultWorkDir      = filepath.Join(".", "data")
	DefaultSQLitePath   = filepath.Join(DefaultWorkDir, "app.db")
	DefaultLogDir       = filepath.Join(DefaultWorkDir, "logs")
	DefaultBackupDir    = filepath.Join(DefaultWorkDir, "backups")
	workDirDatabaseName = filepath.Base(DefaultSQLitePath)
	workDirLogsName     = filepath.Base(DefaultLogDir)
	workDirBackupsName  = filepath.Base(DefaultBackupDir)
)

type Config struct {
	UnifiedLogin             bool
	CustomerViewPort         int
	CustomerViewToken        string `json:"-"`
	CustomerViewPasswordHash string `json:"-"`
	CustomerBoardDir         string
	CustomerBoardSites       []string
	// AppHost 是 Web 服务监听主机；空值保持监听所有可用网络接口的现有行为。
	AppHost string
	// AppPort 是 Web 服务监听端口。
	AppPort string
	// AppBasePath 是 Web 服务部署子路径，空值表示根路径。
	AppBasePath string
	// CPAPublicURL 是浏览器访问 CPA 的公开地址；为空时前端按同源根路径跳转。
	CPAPublicURL string
	// TrustedProxyCIDRs 是除本机 loopback 外允许提供客户端转发地址的代理网段。
	TrustedProxyCIDRs []string
	// TLSEnabled 控制是否以 HTTPS 模式启动 HTTP 服务。
	TLSEnabled bool
	// TLSCertFile 是 HTTPS 证书文件路径。
	TLSCertFile string
	// TLSKeyFile 是 HTTPS 私钥文件路径。
	TLSKeyFile string
	// CPABaseURL 是 CPA 服务基础地址。
	CPABaseURL string
	// CPAManagementKey 是访问 CPA 管理数据的密钥。
	CPAManagementKey string
	// CPARequestLogAccessEnabled 控制是否允许通过 Keeper 访问 CPA request log。
	CPARequestLogAccessEnabled bool
	// RedisQueueAddr 是 CPA management data stream 的 TCP 地址，空值时按 CPA_BASE_URL 推导。
	RedisQueueAddr string
	// RedisQueueTLS 控制是否使用 TLS 连接 Redis 队列。
	RedisQueueTLS bool
	// RedisQueueBatchSize 是单次 Redis LPOP 最多拉取的消息数。
	RedisQueueBatchSize int
	// RedisQueueRetryInterval sets the initial ingestion retry delay.
	RedisQueueRetryInterval time.Duration
	// MetadataSyncInterval 是 auth files 和 provider metadata 的固定刷新间隔。
	MetadataSyncInterval time.Duration
	// QuotaRefreshWorkerLimit 是 Auth Files 限额刷新队列的最大并发数。
	QuotaRefreshWorkerLimit int
	// QuotaUpstreamResponsesEnabled 控制是否缓存并返回限额查询的原始上游响应。
	QuotaUpstreamResponsesEnabled bool
	// WorkDir 是应用工作目录，数据库、日志和备份默认从这里派生。
	WorkDir string
	// SQLitePath 是 SQLite 数据库文件路径。
	SQLitePath string
	// BackupEnabled 控制是否保存 SQLite 数据库备份文件。
	BackupEnabled bool
	// BackupDir 是 SQLite 数据库备份目录。
	BackupDir string
	// BackupInterval 是两次备份写入之间的最小间隔。
	BackupInterval time.Duration
	// BackupRetentionDays 是备份文件保留天数。
	BackupRetentionDays int
	// UsageRawRetentionDays 是原始请求总保留天数；0 永久保留，仅清理归档表。
	UsageRawRetentionDays int
	// RequestTimeout 是访问 CPA HTTP 和 Redis TCP 的超时时间。
	RequestTimeout time.Duration
	// TLSSkipVerify 控制是否跳过 CPA HTTPS 和 Redis 队列 TLS 的证书验证。
	TLSSkipVerify bool
	// LogLevel 是应用日志级别。
	LogLevel string
	// LogFileEnabled 控制是否写入持久化日志文件。
	LogFileEnabled bool
	// LogDir 是应用日志文件目录。
	LogDir string
	// LogRetentionDays 是日志保留天数，0 表示不自动清理。
	LogRetentionDays int
	// AuthEnabled 控制是否启用登录保护。
	AuthEnabled bool
	// LoginPassword 是启用登录保护时使用的登录密码。
	LoginPassword string
	// LoginPasswordHash accepts a bcrypt hash instead of a plaintext login password.
	LoginPasswordHash string
	// AuthSessionTTL 是登录 session 有效时长。
	AuthSessionTTL time.Duration
	// HideAPIKeyPlaintext omits plaintext keys from the administrator settings response.
	HideAPIKeyPlaintext bool
}

type LoadOptions struct {
	EnvFile string
	AppHost string
}

var executableDir = func() (string, error) {
	executablePath, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.Dir(executablePath), nil
}

func LoadFromEnv() (*Config, error) {
	return Load(LoadOptions{})
}

func (cfg Config) ListenAddress() string {
	return net.JoinHostPort(cfg.AppHost, cfg.AppPort)
}

func Load(options LoadOptions) (*Config, error) {
	envBaseDir, err := loadDotEnv(options)
	if err != nil {
		return nil, err
	}
	if err := applyProjectTimeZone(); err != nil {
		return nil, err
	}

	redisQueueBatchSize, err := getInt("REDIS_QUEUE_BATCH_SIZE", RedisQueueBatchSizeDefault)
	if err != nil {
		return nil, err
	}
	if redisQueueBatchSize <= 0 {
		return nil, fmt.Errorf("REDIS_QUEUE_BATCH_SIZE must be positive")
	}
	if redisQueueBatchSize > cpa.ManagementUsageQueueMaxBatchSize {
		return nil, fmt.Errorf("REDIS_QUEUE_BATCH_SIZE must be <= %d", cpa.ManagementUsageQueueMaxBatchSize)
	}

	redisQueueRetryInterval, err := getDuration("REDIS_QUEUE_RETRY_INTERVAL", time.Second)
	if err != nil {
		return nil, err
	}
	if redisQueueRetryInterval <= 0 {
		return nil, fmt.Errorf("REDIS_QUEUE_RETRY_INTERVAL must be positive")
	}

	quotaRefreshWorkerLimit, err := getInt("QUOTA_REFRESH_WORKER_LIMIT", QuotaRefreshWorkerLimitDefault)
	if err != nil {
		return nil, err
	}
	if quotaRefreshWorkerLimit <= 0 {
		return nil, fmt.Errorf("QUOTA_REFRESH_WORKER_LIMIT must be positive")
	}
	if quotaRefreshWorkerLimit > QuotaRefreshWorkerLimitMax {
		return nil, fmt.Errorf("QUOTA_REFRESH_WORKER_LIMIT must be <= %d", QuotaRefreshWorkerLimitMax)
	}
	quotaUpstreamResponsesEnabled, err := getBool("QUOTA_UPSTREAM_RESPONSES_ENABLED", false)
	if err != nil {
		return nil, err
	}

	requestTimeout, err := getDuration("REQUEST_TIMEOUT", 30*time.Second)
	if err != nil {
		return nil, err
	}

	backupEnabled, err := getBool("BACKUP_ENABLED", true)
	if err != nil {
		return nil, err
	}

	backupInterval, err := getDuration("BACKUP_INTERVAL", 24*time.Hour)
	if err != nil {
		return nil, err
	}
	if backupInterval <= 0 {
		return nil, fmt.Errorf("BACKUP_INTERVAL must be positive")
	}

	backupRetentionDays, err := getInt("BACKUP_RETENTION_DAYS", 7)
	if err != nil {
		return nil, err
	}
	if backupRetentionDays < 0 {
		return nil, fmt.Errorf("BACKUP_RETENTION_DAYS must be non-negative")
	}
	usageRawRetentionDays, err := getInt("USAGE_RAW_RETENTION_DAYS", 0)
	if err != nil {
		return nil, err
	}
	if usageRawRetentionDays != 0 && usageRawRetentionDays < 90 {
		logrus.WithField("usage_raw_retention_days", usageRawRetentionDays).Warn("unsupported USAGE_RAW_RETENTION_DAYS; using 0 (archived events retained permanently)")
		usageRawRetentionDays = 0
	}
	logFileEnabled, err := getBool("LOG_FILE_ENABLED", true)
	if err != nil {
		return nil, err
	}
	logRetentionDays, err := getInt("LOG_RETENTION_DAYS", 7)
	if err != nil {
		return nil, err
	}
	if logRetentionDays < 0 {
		return nil, fmt.Errorf("LOG_RETENTION_DAYS must be non-negative")
	}

	authSessionTTL, err := getDuration("AUTH_SESSION_TTL", 7*24*time.Hour)
	if err != nil {
		return nil, err
	}
	if authSessionTTL <= 0 {
		return nil, fmt.Errorf("AUTH_SESSION_TTL must be positive")
	}

	authEnabledValue := strings.TrimSpace(os.Getenv("AUTH_ENABLED"))
	authEnabled, err := getBool("AUTH_ENABLED", true)
	if err != nil {
		return nil, err
	}
	hideAPIKeyPlaintext, err := getBool("HIDE_API_KEY_PLAINTEXT", false)
	if err != nil {
		return nil, err
	}
	trustedProxyCIDRs, err := getCIDRs("TRUSTED_PROXY_CIDRS")
	if err != nil {
		return nil, err
	}
	tlsEnabled, err := getBool("TLS_ENABLED", false)
	if err != nil {
		return nil, err
	}

	tlsSkipVerify, err := getBool("TLS_SKIP_VERIFY", false)
	if err != nil {
		return nil, err
	}

	redisQueueTLS, err := getBool("REDIS_QUEUE_TLS", false)
	if err != nil {
		return nil, err
	}
	cpaRequestLogAccessEnabled, err := getBool("CPA_REQUEST_LOG_ACCESS_ENABLED", false)
	if err != nil {
		return nil, err
	}

	appBasePath, err := normalizeBasePath(strings.TrimSpace(os.Getenv("APP_BASE_PATH")))
	if err != nil {
		return nil, fmt.Errorf("APP_BASE_PATH is invalid: %w", err)
	}

	workDir := getString("WORK_DIR", DefaultWorkDir)

	cfg := &Config{
		AppHost:                       strings.TrimSpace(os.Getenv("APP_HOST")),
		AppPort:                       getString("APP_PORT", "8080"),
		AppBasePath:                   appBasePath,
		CPAPublicURL:                  strings.TrimSpace(os.Getenv("CPA_PUBLIC_URL")),
		TrustedProxyCIDRs:             trustedProxyCIDRs,
		TLSEnabled:                    tlsEnabled,
		TLSCertFile:                   strings.TrimSpace(os.Getenv("TLS_CERT_FILE")),
		TLSKeyFile:                    strings.TrimSpace(os.Getenv("TLS_KEY_FILE")),
		CPABaseURL:                    strings.TrimSpace(os.Getenv("CPA_BASE_URL")),
		CPAManagementKey:              strings.TrimSpace(os.Getenv("CPA_MANAGEMENT_KEY")),
		CPARequestLogAccessEnabled:    cpaRequestLogAccessEnabled,
		RedisQueueAddr:                strings.TrimSpace(os.Getenv("REDIS_QUEUE_ADDR")),
		RedisQueueTLS:                 redisQueueTLS,
		RedisQueueBatchSize:           redisQueueBatchSize,
		RedisQueueRetryInterval:       redisQueueRetryInterval,
		MetadataSyncInterval:          MetadataSyncIntervalDefault,
		QuotaRefreshWorkerLimit:       quotaRefreshWorkerLimit,
		QuotaUpstreamResponsesEnabled: quotaUpstreamResponsesEnabled,
		WorkDir:                       workDir,
		SQLitePath:                    filepath.Join(workDir, workDirDatabaseName),
		BackupEnabled:                 backupEnabled,
		BackupDir:                     filepath.Join(workDir, workDirBackupsName),
		BackupInterval:                backupInterval,
		BackupRetentionDays:           backupRetentionDays,
		RequestTimeout:                requestTimeout,
		TLSSkipVerify:                 tlsSkipVerify,
		LogLevel:                      getString("LOG_LEVEL", "info"),
		LogFileEnabled:                logFileEnabled,
		LogDir:                        filepath.Join(workDir, workDirLogsName),
		LogRetentionDays:              logRetentionDays,
		AuthEnabled:                   authEnabled,
		LoginPassword:                 strings.TrimSpace(os.Getenv("LOGIN_PASSWORD")),
		LoginPasswordHash:             strings.TrimSpace(os.Getenv("LOGIN_PASSWORD_HASH")),
		AuthSessionTTL:                authSessionTTL,
		HideAPIKeyPlaintext:           hideAPIKeyPlaintext,
		UsageRawRetentionDays:         usageRawRetentionDays,
	}
	if appHost := strings.TrimSpace(options.AppHost); appHost != "" {
		cfg.AppHost = appHost
	}
	if cfg.CPABaseURL == "" {
		return nil, fmt.Errorf("CPA_BASE_URL is required")
	}
	if cfg.CPAManagementKey == "" {
		return nil, fmt.Errorf("CPA_MANAGEMENT_KEY is required")
	}
	cfg.UnifiedLogin, err = getBool("KEEPER_UNIFIED_LOGIN", false)
	if err != nil {
		return nil, err
	}
	cfg.CustomerBoardDir = strings.TrimSpace(os.Getenv("CUSTOMER_BOARD_DIR"))
	if port := strings.TrimSpace(os.Getenv("CUSTOMER_VIEW_PORT")); port != "" {
		n, e := strconv.Atoi(port)
		token := os.Getenv("CUSTOMER_VIEW_TOKEN")
		if e != nil || n < 1024 || n > 65535 || !regexp.MustCompile(`^[a-f0-9]{64}$`).MatchString(token) {
			return nil, fmt.Errorf("customer view needs a valid port and a 32-byte hex gateway token")
		}
		hash := strings.TrimSpace(os.Getenv("CUSTOMER_VIEW_PASSWORD_HASH"))
		if cost, err := bcrypt.Cost([]byte(hash)); err != nil || len(hash) != 60 || cost < bcrypt.MinCost || cost > 16 || !regexp.MustCompile(`^\$2[aby]\$[0-9]{2}\$[a-zA-Z0-9./]{53}$`).MatchString(hash) {
			return nil, fmt.Errorf("CUSTOMER_VIEW_PASSWORD_HASH must be a valid bcrypt hash")
		}
		for _, secret := range []string{cfg.CPAManagementKey, cfg.LoginPassword, token} {
			if secret != "" && bcrypt.CompareHashAndPassword([]byte(hash), []byte(secret)) == nil {
				return nil, fmt.Errorf("customer access requires a separate password")
			}
		}
		if hash == cfg.LoginPasswordHash {
			return nil, fmt.Errorf("customer access requires a separate password")
		}
		cfg.CustomerViewPasswordHash = hash
		cfg.CustomerViewPort = n
		cfg.CustomerViewToken = token
	}
	if cfg.UnifiedLogin && (!cfg.AuthEnabled || cfg.CustomerViewPort == 0 || cfg.CustomerBoardDir != "") {
		return nil, fmt.Errorf("KEEPER_UNIFIED_LOGIN requires admin authentication, the customer listener and no static snapshot")
	}
	if cfg.CustomerBoardDir != "" {
		if !filepath.IsAbs(cfg.CustomerBoardDir) || filepath.Dir(filepath.Clean(cfg.CustomerBoardDir)) == filepath.Clean(cfg.CustomerBoardDir) {
			return nil, fmt.Errorf("CUSTOMER_BOARD_DIR must be an absolute, dedicated directory")
		}
		if info, err := os.Stat(cfg.CustomerBoardDir); err != nil || !info.IsDir() {
			return nil, fmt.Errorf("CUSTOMER_BOARD_DIR must already exist")
		}
	}
	if cfg.CustomerBoardDir != "" {
		// Site links are visible to every reader. Only allow HTTPS hostnames, with no embedded credentials or query strings.
		sitePattern := regexp.MustCompile(`^https://([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,63}$`)
		for _, site := range strings.Fields(os.Getenv("CUSTOMER_BOARD_SITES")) {
			site = strings.TrimSuffix(site, "/")
			if !sitePattern.MatchString(site) {
				return nil, fmt.Errorf("CUSTOMER_BOARD_SITES requires space-separated HTTPS origins")
			}
			cfg.CustomerBoardSites = append(cfg.CustomerBoardSites, site)
		}
	}
	if cfg.AuthEnabled {
		if cfg.LoginPassword != "" && cfg.LoginPasswordHash != "" {
			return nil, fmt.Errorf("set only one of LOGIN_PASSWORD or LOGIN_PASSWORD_HASH")
		}
		if cfg.LoginPassword == "" && cfg.LoginPasswordHash == "" {
			if authEnabledValue == "" {
				return nil, fmt.Errorf("AUTH_ENABLED is not set, so authentication defaults to true; LOGIN_PASSWORD is required unless LOGIN_PASSWORD_HASH is set")
			}
			return nil, fmt.Errorf("LOGIN_PASSWORD or LOGIN_PASSWORD_HASH is required when AUTH_ENABLED is true")
		}
		if cfg.LoginPasswordHash != "" {
			if _, err := bcrypt.Cost([]byte(cfg.LoginPasswordHash)); err != nil || len(cfg.LoginPasswordHash) != 60 {
				return nil, fmt.Errorf("LOGIN_PASSWORD_HASH must be a valid bcrypt hash")
			}
		}
		if cfg.LoginPassword == publicLoginPasswordPlaceholder {
			return nil, fmt.Errorf("LOGIN_PASSWORD must not use the public example value %q", publicLoginPasswordPlaceholder)
		}
	}
	if cfg.TLSEnabled {
		if cfg.TLSCertFile == "" {
			return nil, fmt.Errorf("TLS_CERT_FILE is required when TLS_ENABLED is true")
		}
		if cfg.TLSKeyFile == "" {
			return nil, fmt.Errorf("TLS_KEY_FILE is required when TLS_ENABLED is true")
		}
	}
	cfg.resolveRelativePaths(envBaseDir)

	return cfg, nil
}

func applyProjectTimeZone() error {
	zoneName := strings.TrimSpace(os.Getenv("TZ"))
	if zoneName == "" {
		zoneName = DefaultTimeZone
		if err := os.Setenv("TZ", zoneName); err != nil {
			return fmt.Errorf("set default TZ: %w", err)
		}
	}
	location, err := time.LoadLocation(zoneName)
	if err != nil {
		return fmt.Errorf("TZ is invalid: %w", err)
	}
	time.Local = location
	return nil
}

func loadDotEnv(options LoadOptions) (string, error) {
	if strings.TrimSpace(options.EnvFile) != "" {
		return loadDotEnvFile(options.EnvFile, true)
	}

	cwd, err := os.Getwd()
	if err != nil {
		return "", fmt.Errorf("get working directory: %w", err)
	}
	if loaded, err := loadOptionalDotEnv(filepath.Join(cwd, ".env")); err != nil || loaded {
		if loaded {
			return cwd, err
		}
		return "", err
	}

	exeDir, err := executableDir()
	if err != nil {
		return "", fmt.Errorf("get executable directory: %w", err)
	}
	loaded, err := loadOptionalDotEnv(filepath.Join(exeDir, ".env"))
	if loaded {
		return exeDir, err
	}
	return "", err
}

func loadOptionalDotEnv(path string) (bool, error) {
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("stat .env: %w", err)
	}
	if err := godotenv.Overload(path); err != nil {
		return false, fmt.Errorf("load .env: %w", err)
	}
	return true, nil
}

func loadDotEnvFile(path string, required bool) (string, error) {
	if _, err := os.Stat(path); err != nil {
		if errors.Is(err, os.ErrNotExist) && !required {
			return "", nil
		}
		return "", fmt.Errorf("stat env file: %w", err)
	}
	if err := godotenv.Overload(path); err != nil {
		return "", fmt.Errorf("load env file: %w", err)
	}
	absolutePath, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolve env file path: %w", err)
	}
	return filepath.Dir(absolutePath), nil
}

func (cfg *Config) resolveRelativePaths(baseDir string) {
	if baseDir == "" {
		return
	}
	cfg.WorkDir = resolveRelativePath(baseDir, cfg.WorkDir)
	cfg.SQLitePath = resolveRelativePath(baseDir, cfg.SQLitePath)
	cfg.LogDir = resolveRelativePath(baseDir, cfg.LogDir)
	cfg.BackupDir = resolveRelativePath(baseDir, cfg.BackupDir)
	cfg.TLSCertFile = resolveRelativePath(baseDir, cfg.TLSCertFile)
	cfg.TLSKeyFile = resolveRelativePath(baseDir, cfg.TLSKeyFile)
}

func resolveRelativePath(baseDir, value string) string {
	if value == "" || filepath.IsAbs(value) {
		return value
	}
	return filepath.Join(baseDir, value)
}

func normalizeBasePath(value string) (string, error) {
	if value == "" || value == "/" {
		return "", nil
	}
	if !strings.HasPrefix(value, "/") {
		return "", fmt.Errorf("must start with '/'")
	}

	normalized := path.Clean(value)
	if normalized == "." || normalized == "/" {
		return "", nil
	}
	if !strings.HasPrefix(normalized, "/") {
		normalized = "/" + normalized
	}
	return normalized, nil
}

func getString(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getCIDRs(key string) ([]string, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return nil, nil
	}

	parts := strings.Split(value, ",")
	result := make([]string, 0, len(parts))
	for _, part := range parts {
		candidate := strings.TrimSpace(part)
		if candidate == "" {
			return nil, fmt.Errorf("%s must contain non-empty CIDR values", key)
		}
		_, network, err := net.ParseCIDR(candidate)
		if err != nil {
			return nil, fmt.Errorf("%s contains invalid CIDR %q: %w", key, candidate, err)
		}
		ones, _ := network.Mask.Size()
		if ones == 0 {
			return nil, fmt.Errorf("%s must not trust every address via %q", key, candidate)
		}
		result = append(result, network.String())
	}
	return result, nil
}

func getDuration(key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid duration: %w", key, err)
	}
	return duration, nil
}

func getBool(key string, fallback bool) (bool, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be a valid bool: %w", key, err)
	}
	return parsed, nil
}

func getInt(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid integer: %w", key, err)
	}
	return parsed, nil
}
