package main

import (
	"fmt"
	"os"
	"strings"

	"scaffold/internal/app/task"
	tmplservice "scaffold/internal/app/template"
	"scaffold/internal/conf"
	"scaffold/internal/pkg/logger"
	"scaffold/internal/repo/db"
	"scaffold/internal/repo/db/dao"
	"scaffold/internal/repo/db/model"
	"scaffold/internal/repo/redis/cache"

	"scaffold/cmd/server/bootstrap"

	"github.com/spf13/cobra"
)

var (
	serveCmd       bool
	templateFlag   string
	outputFlag     string
	configFlag     string
	setFlags       []string
	nonInteractive bool
	dryRunFlag     bool
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "scaffold",
		Short: "A universal project scaffolding tool",
		Long: `Scaffold helps you generate projects from templates via web UI or CLI.

Examples:
  scaffold list
  scaffold init my-service -t cloudwego -o ./out --yes
  scaffold init my-service -t web --set css_framework=none --yes
  scaffold --serve`,
		Run: func(cmd *cobra.Command, args []string) {
			if serveCmd {
				startServer()
			} else {
				cmd.Help()
			}
		},
	}

	rootCmd.PersistentFlags().StringVar(&configFlag, "config", "", "Configuration file path")

	rootCmd.Flags().BoolVarP(&serveCmd, "serve", "s", false, "Start web server")
	rootCmd.Flags().StringP("port", "p", "9090", "Server port")
	rootCmd.Flags().String("host", "0.0.0.0", "Server host")
	rootCmd.Flags().String("cache-dir", "./cache", "Cache directory")
	rootCmd.Flags().Bool("debug", false, "Enable debug mode")
	rootCmd.Flags().String("access-key", "", "Access key for API authentication")
	rootCmd.Flags().Bool("db-enable", false, "Enable database storage")
	rootCmd.Flags().String("db-driver", "sqlite", "Database driver (sqlite/mysql/postgres)")
	rootCmd.Flags().String("db-host", "localhost", "Database host")
	rootCmd.Flags().Int("db-port", 3306, "Database port")
	rootCmd.Flags().String("db-user", "root", "Database user")
	rootCmd.Flags().String("db-password", "", "Database password")
	rootCmd.Flags().String("db-name", "./data/scaffold.db", "Database name or path")

	initCmd := &cobra.Command{
		Use:   "init [project-name]",
		Short: "Initialize a new project interactively (or with --yes)",
		Args:  cobra.MaximumNArgs(1),
		Run:   runInit,
	}
	initCmd.Flags().StringVarP(&templateFlag, "template", "t", "", "Template ID to use")
	initCmd.Flags().StringVarP(&outputFlag, "output", "o", ".", "Output directory")
	initCmd.Flags().StringArrayVar(&setFlags, "set", nil, "Set variable k=v (repeatable)")
	initCmd.Flags().BoolVarP(&nonInteractive, "yes", "y", false, "Non-interactive mode (requires -t)")
	initCmd.Flags().BoolVar(&nonInteractive, "non-interactive", false, "Alias of --yes")
	initCmd.Flags().BoolVar(&dryRunFlag, "dry-run", false, "Validate and list files without writing")

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List available templates",
		Run:   runList,
	}

	rootCmd.AddCommand(initCmd, listCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func startServer() {
	if configFlag != "" {
		os.Setenv("CONFIG_PATH", configFlag)
	}

	h, err := bootstrap.Bootstrap()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
		os.Exit(1)
	}

	cfg := conf.GlobalConfig
	fmt.Printf("Scaffold server running at http://%s\n", cfg.GetServerAddr())
	h.Spin()
}

func runInit(cmd *cobra.Command, args []string) {
	projectName := ""
	if len(args) > 0 {
		projectName = args[0]
	}

	sets, err := parseSetFlags(setFlags)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	opts := initOptions{
		templateID:     templateFlag,
		outputDir:      outputFlag,
		sets:           sets,
		nonInteractive: nonInteractive,
		dryRun:         dryRunFlag,
	}

	// dry-run 或有 -t 且无 TTY 时走非交互
	if opts.dryRun || (opts.templateID != "" && !isTerminal()) {
		opts.nonInteractive = true
	}

	svc := createTemplateService()
	templates := svc.ListTemplates()
	if len(templates) == 0 {
		fmt.Fprintln(os.Stderr, "No templates available.")
		fmt.Fprintln(os.Stderr, "Add local templates under ./templates/*/scaffold.yaml,")
		fmt.Fprintln(os.Stderr, "or set template.extra_paths in config, or POST /api/templates.")
		os.Exit(1)
	}

	if err := runBubbleTeaUI(svc, projectName, opts); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func runList(cmd *cobra.Command, args []string) {
	svc := createTemplateService()
	templates := svc.ListTemplates()

	if len(templates) == 0 {
		fmt.Println("No templates available.")
		return
	}

	fmt.Println("Available templates:")
	for _, t := range templates {
		kind := "remote"
		if t.Local {
			kind = "local"
		}
		fmt.Printf("  - %-16s %-24s [%s] %s\n", t.ID, t.Name, kind, t.Description)
	}
}

func parseSetFlags(pairs []string) (map[string]string, error) {
	out := map[string]string{}
	for _, p := range pairs {
		k, v, ok := strings.Cut(p, "=")
		if !ok || k == "" {
			return nil, fmt.Errorf("invalid --set %q, want k=v", p)
		}
		out[k] = v
	}
	return out, nil
}

func isTerminal() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func createTemplateService() *tmplservice.Service {
	// CLI 路径此前未 Init logger，LoadFromDatabase/Info 会 nil panic
	logger.InitDefault()

	if err := conf.Init(configFlag); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: failed to load config, using defaults: %v\n", err)
	}
	cfg := conf.GlobalConfig

	var opts []tmplservice.ServiceOption

	if cfg.Database.Enable {
		if err := db.Init(&cfg.Database); err == nil {
			db.AutoMigrate(&model.TemplateModel{})
			repo := dao.NewGormTemplateRepository(db.DB)
			opts = append(opts, tmplservice.WithRepository(repo))
		} else {
			fmt.Fprintf(os.Stderr, "Warning: database init failed: %v\n", err)
		}
	}

	templateCache := cache.NewTemplateCache(cfg.Server.CacheDir, cfg.Redis.Enable && cfg.Redis.Host != "")
	opts = append(opts, tmplservice.WithCache(templateCache))

	roots := append([]string{cfg.Template.StoragePath}, cfg.Template.ExtraPaths...)
	roots = append(roots, cfg.Template.AllowedDirs...)
	opts = append(opts, tmplservice.WithAllowedRoots(roots...))

	svc := tmplservice.NewService(cfg.Server.CacheDir, opts...)
	svc.LoadFromDatabase()

	// 自动加载本地模板（storage_path + extra_paths）
	if err := svc.LoadLocalTemplates(cfg.Template.StoragePath, cfg.Template.ExtraPaths...); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: load local templates: %v\n", err)
	}

	_ = task.NewService()

	return svc
}
