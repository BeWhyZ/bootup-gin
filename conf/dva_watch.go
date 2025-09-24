package conf

import (
	"sync"
)

type Prompts struct {
	LlmChatResultTypeLessonAiReport            string `json:"lesson_ai_report"`
	LlmChatResultTypeUserDashboardAiSuggestion string `json:"dashboard_ai_suggestion"`
	LlmChatResultTypeDailyTaskAiExplanation    string `json:"daily_task_ai_explanation"`
}

type PromptsWatcherConfig struct {
	prompts *Prompts
	rwMutex sync.RWMutex
}

func (w *PromptsWatcherConfig) Get() *Prompts {
	w.rwMutex.RLock()
	defer w.rwMutex.RUnlock()
	return w.prompts
}

func (w *PromptsWatcherConfig) Set(prompts *Prompts) {
	w.rwMutex.Lock()
	defer w.rwMutex.Unlock()
	w.prompts = prompts
}

type InternalUsers struct {
	// 课程内容测试帐号 userIDs
	Course []uint64 `json:"user_ids_for_course"`
	// 功能测试帐号 userIDs
	Functional []uint64 `json:"user_ids_for_functional"`
}

func (i InternalUsers) Count() int {
	return len(i.Course) + len(i.Functional)
}

type InternalUsersConfig struct {
	mCourse     map[uint64]struct{} `json:"-"`
	mFunctional map[uint64]struct{} `json:"-"`
	users       *InternalUsers
	rwMutex     sync.RWMutex
}

func (w *InternalUsersConfig) GetCourseMap() map[uint64]struct{} {
	w.rwMutex.RLock()
	defer w.rwMutex.RUnlock()
	return w.mCourse
}

func (w *InternalUsersConfig) GetFunctionalMap() map[uint64]struct{} {
	w.rwMutex.RLock()
	defer w.rwMutex.RUnlock()
	return w.mFunctional
}

func (w *InternalUsersConfig) GetLogins() *InternalUsers {
	w.rwMutex.RLock()
	defer w.rwMutex.RUnlock()
	return w.users
}

func (w *InternalUsersConfig) GetInternalUsers() (users *InternalUsers) {
	w.rwMutex.RLock()
	defer w.rwMutex.RUnlock()
	return w.users
}

func (w *InternalUsersConfig) Set(userIDs *InternalUsers) {
	w.rwMutex.Lock()
	defer w.rwMutex.Unlock()
	w.users = userIDs
	m := make(map[uint64]struct{}, len(userIDs.Course))
	for _, l := range userIDs.Course {
		m[l] = struct{}{}
	}
	w.mCourse = m

	mF := make(map[uint64]struct{}, len(userIDs.Functional))
	for _, l := range userIDs.Functional {
		mF[l] = struct{}{}
	}
	w.mFunctional = mF

}

func (w *InternalUsersConfig) IsExistInCourse(userID uint64) bool {
	if w.mCourse == nil && w.GetLogins() != nil && w.GetLogins().Count() > 0 {
		w.Set(w.users)
	}
	_, exists := w.GetCourseMap()[userID]
	return exists
}

func (w *InternalUsersConfig) IsExistInFunctional(userID uint64) bool {
	if w.mFunctional == nil && w.GetLogins() != nil && w.GetLogins().Count() > 0 {
		w.Set(w.users)
	}
	_, exists := w.GetFunctionalMap()[userID]
	return exists
}
