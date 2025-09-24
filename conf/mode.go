package conf

// AppMode application running mode
type AppMode string

// Predefined AppMode
const (
	AppModeProd    AppMode = "production"  // run at production env, disable debug and pretty log etc
	AppModeDev     AppMode = "development" // run at develop env
	AppModeLocal   AppMode = "local"       // run at local develop env
	AppModeTest    AppMode = "test"        // run at test env
	AppModeStaging AppMode = "staging"     // run at staging env
)

// IsProd returns AppMode run as Production mode or not
func (mode AppMode) IsProd() bool {
	return mode == AppModeProd
}

func (mode AppMode) IsStaging() bool {
	return mode == AppModeStaging
}

func (mode AppMode) IsTest() bool {
	return mode == AppModeTest
}

func (mode AppMode) IsDev() bool {
	return mode == AppModeDev
}

func (mode AppMode) IsLocal() bool {
	return mode == AppModeLocal
}
