package main

import (
	"example.com/platform/bootup/internal/handler/job"
	"example.com/platform/bootup/internal/server"

	"github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var (
	rootCmd = &cobra.Command{
		Use: "job",
	}

	userDailyTaskCmd = &cobra.Command{
		Use:   "user-daily-task",
		Short: "User Daily Task",
		Run: func(cmd *cobra.Command, args []string) {
			s := InitializeJobServer()
			err := s.Init()
			if err != nil {
				logrus.Fatal(err)
			}
			err = s.Run(server.UserDailyTask, cmd.Flags())
			if err != nil {
				logrus.Fatal(err)
			}
			return
		},
	}

	dataMigrationCmd = &cobra.Command{
		Use:   "data-migration",
		Short: "Data Migration",
		Run: func(cmd *cobra.Command, args []string) {
			s := InitializeJobServer()
			err := s.Init()
			if err != nil {
				logrus.Fatal(err)
			}
			err = s.Run(server.DataMigration, cmd.Flags())
			if err != nil {
				logrus.Fatal(err)
			}
		},
	}
)

// userDailyTaskCmd flags
var (
	userDailyTaskCmdStart     string
	userDailyTaskCmdDays      int
	userDailyTaskCmdUserIDs   []string
	dataMigrationCmdSessionID string
)

func userDailyTaskCmdFlags() {
	userDailyTaskCmd.Flags().StringVarP(&userDailyTaskCmdStart, job.UserDailyTaskDateStart, "s", "", "生成用户每日任务的起始日期(格式: 2006-01-02)")
	userDailyTaskCmd.Flags().IntVarP(&userDailyTaskCmdDays, job.UserDailyTaskDays, "d", 1, "需要生成的用户每日任务的天数(默认一天)")
	userDailyTaskCmd.Flags().StringSliceVar(&userDailyTaskCmdUserIDs, job.UserDailyTaskUseIDs, []string{}, "指定需要生成的用户ID列表,如果指定来该列表则只会为这些用户生成")
	dataMigrationCmd.Flags().StringVarP(&dataMigrationCmdSessionID, job.SessionID, "s", "", "指定需要迁移的sessionID")
}

func init() {
	rootCmd.AddCommand(userDailyTaskCmd)
	rootCmd.AddCommand(dataMigrationCmd)
}
