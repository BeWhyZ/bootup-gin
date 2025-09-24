package constantx

type TaskType string

const (
	TaskTypeLessonFinished              TaskType = "app::task::lesson-finished"
	TaskTypeCourseUpdated               TaskType = "app::task::course-updated"
	TaskTypeNewLessonsForUserLessonList TaskType = "app::task::new-lessons-for-user-lesson-list"
	TaskTypeCronUserDailyTask           TaskType = "app::cron::gen-user-daily-task"
)

func (t TaskType) String() string {
	return string(t)
}

type TaskQueue string

const (
	TaskQueueAppQueue  TaskQueue = "app::cron::gen-user-daily-task"
	TaskQueueImmediate TaskQueue = "app::immediate" // 实时性要求高的任务
	TaskQueueUrgent    TaskQueue = "app::urgent"    // 紧急后台任务
	TaskQueueHigh      TaskQueue = "app::high"      // 高优先级任务
	TaskQueueDefault   TaskQueue = "app::default"   // 默认任务
	TaskQueueLow       TaskQueue = "app::low"       // 可延迟的任务
	TaskQueueBatch     TaskQueue = "app::batch"     // 批量处理任务
)

type LessonIsFinishedPayload struct {
}

func (t TaskQueue) String() string {
	return string(t)
}
