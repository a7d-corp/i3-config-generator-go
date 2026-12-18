package main

import (
	"fmt"
	"log"
	"os"

	"github.com/a7d-corp/i3-config-generator-go/cli"
	"github.com/a7d-corp/i3-config-generator-go/config"
	"github.com/a7d-corp/i3-config-generator-go/template"
)

func main() {
	args, err := cli.NewCLI().Parse(os.Args)
	if err != nil {
		log.Fatalf("Error parsing arguments: %v", err)
	}

	loader := config.NewLoader("")
	var cfg *config.Config
	if args.ConfigPath != "" {
		cfg, err = loader.LoadFromFile(args.ConfigPath)
	} else {
		cfg, err = loader.Load()
	}
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}
	fmt.Printf("✓ Configuration loaded successfully\n")

	// Fail before monitor detection if the layout does not exist.
	if _, err := cfg.GetLayout(args.LayoutName); err != nil {
		log.Fatal(err)
	}

	fmt.Printf("✓ Detecting monitors...\n")
	monitors, err := cfg.CreateDetector().DetectMonitors()
	if err != nil {
		log.Fatalf("Failed to detect monitors: %v", err)
	}
	fmt.Printf("✓ Detected %d monitors: %v\n", len(monitors.All), monitors.All)
	fmt.Printf("  - Primary: %s, Left: %s, Right: %s\n", monitors.Primary, monitors.Left, monitors.Right)

	fmt.Printf("✓ Rendering i3 configuration for layout: %s\n", args.LayoutName)
	content, err := template.NewRenderer(args.TemplatePath).Render(cfg, args.LayoutName, monitors)
	if err != nil {
		log.Fatalf("Failed to render template: %v", err)
	}

	fmt.Printf("✓ Writing configuration to: %s\n", args.OutputPath)
	if err := template.WriteFile(args.OutputPath, content); err != nil {
		log.Fatalf("Failed to write configuration file: %v", err)
	}

	fmt.Printf("\n🎉 i3 configuration generated successfully!\n")
	fmt.Printf("   Layout: %s\n", args.LayoutName)
	fmt.Printf("   Output: %s\n", args.OutputPath)
	fmt.Printf("   Size: %.1f KB\n", float64(len(content))/1024)

	fmt.Println("\nTo use this configuration:")
	fmt.Printf("   1. Restart i3: i3-msg restart\n")
	fmt.Printf("   2. Or reload config: i3-msg reload\n")
}
