package v1alpha1

import "time"

// TypeMeta is a lightweight Kubernetes-style apiVersion/kind envelope.
type TypeMeta struct {
	APIVersion string `json:"apiVersion,omitempty"`
	Kind       string `json:"kind,omitempty"`
}

// ObjectMeta is a lightweight metadata envelope.
type ObjectMeta struct {
	Name      string            `json:"name,omitempty"`
	Namespace string            `json:"namespace,omitempty"`
	Labels    map[string]string `json:"labels,omitempty"`
}

// ListMeta is minimal list metadata.
type ListMeta struct {
	Continue string `json:"continue,omitempty"`
}

// Duration is a simple wrapper to serialize duration strings.
type Duration struct {
	Duration string `json:"duration,omitempty"`
}

// Condition captures status state transitions.
type Condition struct {
	Type               string    `json:"type"`
	Status             string    `json:"status"`
	Reason             string    `json:"reason,omitempty"`
	Message            string    `json:"message,omitempty"`
	LastTransitionTime time.Time `json:"lastTransitionTime,omitempty"`
}

// ChaosExperiment defines a chaos experiment custom resource.
type ChaosExperiment struct {
	TypeMeta   `json:",inline"`
	ObjectMeta `json:"metadata,omitempty"`

	Spec   ChaosExperimentSpec   `json:"spec,omitempty"`
	Status ChaosExperimentStatus `json:"status,omitempty"`
}

// ChaosExperimentSpec describes the desired experiment behavior.
type ChaosExperimentSpec struct {
	Target   TargetSelector `json:"target"`
	Faults   []FaultSpec    `json:"faults"`
	Schedule ScheduleSpec   `json:"schedule,omitempty"`
	Safety   SafetySpec     `json:"safety,omitempty"`
	Rollback RollbackSpec   `json:"rollback,omitempty"`
	DryRun   bool           `json:"dryRun,omitempty"`
}

// TargetSelector scopes which objects are eligible for disruption.
type TargetSelector struct {
	Namespaces    []string          `json:"namespaces,omitempty"`
	LabelSelector map[string]string `json:"labelSelector,omitempty"`
	PodSelector   map[string]string `json:"podSelector,omitempty"`
	NodeSelector  map[string]string `json:"nodeSelector,omitempty"`
}

// FaultSpec describes one disruption action.
type FaultSpec struct {
	Type      FaultType          `json:"type"`
	Mode      FaultMode          `json:"mode,omitempty"`
	Duration  Duration           `json:"duration,omitempty"`
	Intensity string             `json:"intensity,omitempty"`
	Args      map[string]string  `json:"args,omitempty"`
}

// ScheduleSpec controls when the experiment runs.
type ScheduleSpec struct {
	Mode     ScheduleMode `json:"mode,omitempty"`
	Cron     string       `json:"cron,omitempty"`
	Interval Duration     `json:"interval,omitempty"`
	StartAt  *time.Time   `json:"startAt,omitempty"`
	EndAt    *time.Time   `json:"endAt,omitempty"`
}

// SafetySpec contains guardrails for blast-radius control.
type SafetySpec struct {
	MaxAffectedPercent      int32    `json:"maxAffectedPercent,omitempty"`
	MaxConcurrentDisruption int32    `json:"maxConcurrentDisruption,omitempty"`
	ProtectedNamespaces     []string `json:"protectedNamespaces,omitempty"`
	EmergencyStop           bool     `json:"emergencyStop,omitempty"`
	Timeout                 Duration `json:"timeout,omitempty"`
}

// RollbackSpec configures rollback and auto-heal.
type RollbackSpec struct {
	Enabled             bool     `json:"enabled,omitempty"`
	OnSLOBreach         bool     `json:"onSLOBreach,omitempty"`
	GracePeriod         Duration `json:"gracePeriod,omitempty"`
	ReconcileToBaseline bool     `json:"reconcileToBaseline,omitempty"`
}

// ChaosExperimentStatus captures current runtime state.
type ChaosExperimentStatus struct {
	Phase              ExperimentPhase `json:"phase,omitempty"`
	ObservedGeneration int64           `json:"observedGeneration,omitempty"`
	StartTime          *time.Time      `json:"startTime,omitempty"`
	EndTime            *time.Time      `json:"endTime,omitempty"`
	AffectedTargets    int32           `json:"affectedTargets,omitempty"`
	Conditions         []Condition     `json:"conditions,omitempty"`
	LastError          string          `json:"lastError,omitempty"`
}

// ChaosExperimentList contains a list of ChaosExperiment.
type ChaosExperimentList struct {
	TypeMeta `json:",inline"`
	ListMeta `json:"metadata,omitempty"`
	Items    []ChaosExperiment `json:"items"`
}

// FaultType defines supported disruption categories.
type FaultType string

const (
	FaultPodKill       FaultType = "PodKill"
	FaultContainerKill FaultType = "ContainerKill"
	FaultNetworkDelay  FaultType = "NetworkDelay"
	FaultNetworkLoss   FaultType = "NetworkLoss"
	FaultCPUStress     FaultType = "CPUStress"
	FaultMemoryStress  FaultType = "MemoryStress"
	FaultNodeDrain     FaultType = "NodeDrain"
)

// FaultMode controls target selection semantics.
type FaultMode string

const (
	FaultModeAll    FaultMode = "All"
	FaultModeOne    FaultMode = "One"
	FaultModeRandom FaultMode = "Random"
	FaultModeFixed  FaultMode = "Fixed"
)

// ScheduleMode defines the runtime trigger for experiments.
type ScheduleMode string

const (
	ScheduleModeOnce     ScheduleMode = "Once"
	ScheduleModeInterval ScheduleMode = "Interval"
	ScheduleModeCron     ScheduleMode = "Cron"
)

// ExperimentPhase defines current status in lifecycle.
type ExperimentPhase string

const (
	PhasePending   ExperimentPhase = "Pending"
	PhaseRunning   ExperimentPhase = "Running"
	PhasePaused    ExperimentPhase = "Paused"
	PhaseCompleted ExperimentPhase = "Completed"
	PhaseFailed    ExperimentPhase = "Failed"
	PhaseAborted   ExperimentPhase = "Aborted"
)
