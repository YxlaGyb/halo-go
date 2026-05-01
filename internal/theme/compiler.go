package theme

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

func (te *TemplateEngine) parseModules(tpl *template.Template, templateDir string) error {
	modulesDir := filepath.Join(templateDir, "modules")
	if _, err := os.Stat(modulesDir); err != nil {
		return nil
	}

	return filepath.Walk(modulesDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(info.Name(), ".html") {
			return nil
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("failed to read module template file %s: %w", path, err)
		}

		relPath, err := filepath.Rel(templateDir, path)
		if err != nil {
			return fmt.Errorf("failed to get relative path for %s: %w", path, err)
		}

		moduleTemplateName := strings.TrimSuffix(relPath, ".html")
		moduleTemplateName = strings.ReplaceAll(moduleTemplateName, string(filepath.Separator), "/")

		_, err = tpl.New(moduleTemplateName).Parse(string(data))
		if err != nil {
			return fmt.Errorf("failed to parse module template %s: %w", moduleTemplateName, err)
		}

		return nil
	})
}
