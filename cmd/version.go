package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

//nolint:gochecknoglobals // 版本信息由构建时 -ldflags 注入，无法避免包级变量
var (
	Version   string
	commitID  string
	buildTime string
	goVersion string
	buildUser string
)

//nolint:gochecknoglobals,forbidigo // cobra 命令必须为包级变量且 Run 内打印版本信息
var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version info of " + Name,
	Run: func(_ *cobra.Command, _ []string) {
		fmt.Printf("Version:   %s\n", Version)
		fmt.Printf("CommitID:  %s\n", commitID)
		fmt.Printf("BuildTime: %s\n", buildTime)
		fmt.Printf("GoVersion: %s\n", goVersion)
		fmt.Printf("BuildUser: %s\n", buildUser)
	},
}
