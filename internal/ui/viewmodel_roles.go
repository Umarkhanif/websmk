package ui

type LetterView struct {
	ID            string
	LetterNumber  string
	LetterType    string
	StudentName   string
	Recipient     string
	IssueDate     string
	SchoolName    string
	SchoolNPSN    string
	SchoolAddress string
	SchoolCity    string
	SchoolPhone   string
	SchoolEmail   string
	SchoolWebsite string
	SignerName    string
	SignerNIP     string
	SignerRole    string
	HmacHash      string
}

type SchoolProfileView struct {
	Name           string
	NPSN           string
	LetterCode     string
	Address        string
	City           string
	Phone          string
	Email          string
	Website        string
	HeadmasterName string
	HeadmasterNIP  string
	LetterReady    bool
}

type LedgerEntryView struct {
	ID               int64
	InvoiceID        string
	ReceiptNumber    string
	TxType           string
	AmountDelta      int
	StudentName      string
	ActorName        string
	PinVerified      bool
	ReversalApproval string
	SignatureHmac    string
	CreatedAt        string
}

type AssignmentView struct {
	ID               string
	ClassName        string
	SubjectName      string
	Title            string
	Description      string
	DueDate          string
	TeacherName      string
	Submitted        bool
	SubmissionID     string
	SubmissionStatus string
	Score            int
	SubmissionCount  int
}

type PklPlacementView struct {
	ID              string
	CompanyName     string
	IndustrySector  string
	Address         string
	GpsLat          float64
	GpsLng          float64
	RadiusMeters    int
	SupervisorName  string
	SupervisorPhone string
	SupervisorPin   string
}

type PklLogView struct {
	ID             string
	StudentID      string
	StudentName    string
	CompanyName    string
	Timestamp      string
	DistanceMeters int
	GeofenceStatus string
	ExifVerified   bool
}

type PklJournalView struct {
	ID                 string
	StudentID          string
	StudentName        string
	PlacementID        string
	CompanyName        string
	Date               string
	ActivityTitle      string
	CompetencyLearned  string
	SupervisorApproved bool
	TeacherApproved    bool
	ApprovalToken      string
}

type StudentDocView struct {
	ID           string
	StudentID    string
	StudentName  string
	DocType      string
	DocName      string
	FileName     string
	BlobID       string
	FileSizeKB   int
	UploadedAt   string
	Status       string
	RejectReason string
}

type TaskSubmissionView struct {
	ID           string
	AssignmentID string
	StudentID    string
	StudentName  string
	SubjectName  string
	TaskTitle    string
	FileName     string
	BlobID       string
	FileSizeKB   int
	SubmittedAt  string
	Status       string
	Score        int
}

type BkkJobView struct {
	ID             string
	CompanyName    string
	JobTitle       string
	TargetedMajors string
	SalaryRange    string
	DeadlineDate   string
	ApplicantCount int
	AlreadyApplied bool
}

type BkkAppView struct {
	ID          string
	JobID       string
	JobTitle    string
	CompanyName string
	StudentID   string
	StudentName string
	AppliedDate string
	Status      string
}

type StudentExpenseView struct {
	ID          string
	StudentID   string
	Category    string
	ItemTitle   string
	Amount      int
	Date        string
	ReceiptNote string
}

type ExamQuestionView struct {
	ID             string
	QuestionNumber int
	// DisplayNumber is the position shown to this student (per-student order).
	DisplayNumber int
	QuestionType  string
	SubjectName   string
	KdCode        string
	QuestionText  string
	Options       []QuizOptionView
	CorrectKey    string
	EssayRubric   string
}

type ExamScheduleView struct {
	ID            string
	SubjectName   string
	TeacherName   string
	DateLabel     string
	TimeSlot      string
	DurationMin   int
	QuestionCount int
	Room          string
	SessionNumber int
	Status        string // "READY", "SUBMITTED", "WAITING", "UPCOMING"
	StatusBadge   string
	BadgeClass    string
	Score         int
	ActionURL     string
	Note          string
}

type ProctorSessionView struct {
	ID            string
	StudentID     string
	Name          string
	NISN          string
	Progress      string
	Status        string
	WarnCount     int
	LockCount     int
	LastViolation string
	UnlockToken   string
	Emergency2h   bool
}

type AttendanceRowView struct {
	ID             string
	StudentID      string
	StudentName    string
	NISN           string
	Status         string
	StatusLabel    string
	GateTapTime    string
	VerifiedSource string
}

type DispensationView struct {
	ID            string
	StudentID     string
	StudentName   string
	ExamPeriod    string
	ClearanceType string
	Reason        string
	ValidUntil    string
	GrantedBy     string
}

type ReversalRequestView struct {
	ID              string
	LedgerID        int64
	TxID            string
	CashierName     string
	AmountOriginal  int
	AmountCorrected int
	Reason          string
	Status          string
	OtpCode         string
}

type ConsultationView struct {
	ID          string
	StudentID   string
	StudentName string
	ParentName  string
	ChosenPath  string
	TopicNote   string
	Status      string
	CreatedAt   string
}

type ViolationView struct {
	ID               string
	StudentID        string
	StudentName      string
	ArticleCode      string
	ArticleTitle     string
	SourceType       string
	PointsDeducted   int
	Status           string
	SummonLetterHash string
	CreatedAt        string
}

type PeerReportView struct {
	ID                   string
	TargetStudentName    string
	TargetStudentClass   string
	ArticleCategory      string
	Location             string
	Description          string
	ReporterClusterHash  string
	DistinctClusterCount int
	Status               string
	CreatedAt            string
	SLABreached          bool
	Messages             []PeerMessageView
	TrackingCode         string
}

// PeerMessageView is one anonymous thread message (FR-BLY-06).
type PeerMessageView struct {
	SenderRole string
	Message    string
	CreatedAt  string
}

type CounselingView struct {
	ID                     string
	StudentID              string
	StudentName            string
	CounselorName          string
	IssueSummary           string
	StartDate              string
	EndDate                string
	RecoveryStatus         string
	DailyCheckinsCompleted int
	Notes                  string
}

type PiketClassroomView struct {
	ID          string
	Name        string
	Subject     string
	Teacher     string
	Time        string
	Room        string
	ScheduleID  string
	Status      string
	StatusClass string
	Note        string
}

type SubstituteAssignmentView struct {
	ID              string
	ClassName       string
	Subject         string
	TeacherName     string
	OriginalTeacher string
	Note            string
}

type GateLogView struct {
	ID          string
	NISN        string
	StudentName string
	LogType     string
	Reason      string
	PassCode    string
	RecordedAt  string
}

type TeacherImpactView struct {
	ID                    string
	TeacherName           string
	NIP                   string
	Subject               string
	CalibratedScoreGrowth float64
	LowConfusionRate      float64
	LeaderValidationRate  float64
	SubstituteBonusPoints float64
	FinalImpactScore      float64
	Notes                 []TeacherNoteView
	ImpactScore           float64
	ImpactEnough          bool
}

// TeacherNoteView is one right-of-reply note with its review state.
type TeacherNoteView struct {
	ID       string
	Note     string
	Reviewed bool
}

type MajorView struct {
	ID               string
	Code             string
	Name             string
	HeadOfMajor      string
	WorkshopRoom     string
	StudentCount     int
	DudiPartnerCount int
}

type SubjectView struct {
	ID   string
	Code string
	Name string
}

type DapodikLogView struct {
	ID            string
	SyncTimestamp string
	EntitySynced  string
	RecordsCount  int
	Status        string
}

type NotFoundPage struct {
	Path     string
	HomeHref string
}

type PublicVerifyPage struct {
	ActiveTab       string
	Query           string
	VerifiedLetter  *LetterView
	VerifiedReceipt *LedgerEntryView
	NotFound        bool
	SelectedJournal *PklJournalView
	ApprovalToken   string
	Notice          string
	Error           string
	CSRFToken       string
}

type StudentPortalPage struct {
	Shell                  RoleShell
	Tab                    string
	RaporWeights           RaporWeightsView
	Student                StudentView
	CbtScore               int
	AttendanceConductScore int
	HolisticScore          string
	Invoice                InvoiceView
	HasInvoice             bool
	IsCleared              bool
	HasDispensation        bool
	Journal                JournalView
	TeacherNotes           string
	AiSmartNotes           string
	Quiz                   QuizView
	QuizQuestions          []QuizQuestionView
	WeeklySchedule         []ScheduleView
	NilaiRows              []NilaiRowView
	NilaiHash              string
	JoinCode               string
	StudentNames           []string
	ReflectionLevel        string
	ReflectionComplaint    string
	ExamQuestions          []ExamQuestionView
	ExamSchedules          []ExamScheduleView
	ActiveExamID           string
	ActiveExamDuration     int
	ActiveSubjectName      string
	ActiveSubjectTeacher   string
	ActiveSubjectRoom      string
	ActiveSubjectTime      string
	CompletedExamsCount    int
	TotalExamsCount        int
	ExamAverageScore       int
	AllExamsGraded         bool
	ExamTier               string
	Proctor                ProctorSessionView
	ExamSubmitted          bool
	ExamScore              int
	Documents              []StudentDocView
	Assignments            []AssignmentView
	TaskSubmissions        []TaskSubmissionView
	PklPlacement           PklPlacementView
	PklLogs                []PklLogView
	PklJournals            []PklJournalView
	BkkJobs                []BkkJobView
	Expenses               []StudentExpenseView
	TotalExpense           int
}

type ParentLeaveView struct {
	ID        string
	LeaveType string
	LeaveDate string
	Note      string
	Status    string
	CreatedAt string
}

type ParentPortalPage struct {
	Shell                  RoleShell
	Tab                    string
	RaporWeights           RaporWeightsView
	Student                StudentView
	CbtScore               int
	AttendanceConductScore int
	HolisticScore          string
	Attendance             AttendanceView
	ReflectionLevel        string
	ReflectionComplaint    string
	Invoices               []InvoiceView
	Ledger                 []LedgerEntryView
	Expenses               []StudentExpenseView
	TotalExpense           int
	Consultations          []ConsultationView
	Leaves                 []ParentLeaveView
	Roadmap                RoadmapView
	WeeklySchedule         []ScheduleView
	Children               []ChildOptionView
}

// ChildOptionView is one child linked to a parent account.
type ChildOptionView struct {
	ID   string
	Name string
}

// RoadmapView is the data-driven cost plan (FR-FIN-17). Available is false when
// no SPP tariff exists yet, so the UI shows an empty state instead of fake numbers.
type RoadmapView struct {
	Available        bool
	RemainingMonths  int
	SPPMonthly       int
	TotalSPP         int
	PKLCost          int
	UKKCost          int
	ToolExpenses     int
	PaidSoFar        int
	RemainingBalance int
}

type TreasurerPortalPage struct {
	Shell            RoleShell
	Tab              string
	TotalBilled      int
	TotalCollected   int
	TotalArrears     int
	CollectionRate   int
	Students         []StudentView
	Invoices         []InvoiceView
	Dispensations    []DispensationView
	Ledger           []LedgerEntryView
	ReversalRequests []ReversalRequestView
	Tariffs          []FeeTariffView
	Recon            ReconView
}

// ReconIssueView is one ledger/invoice mismatch surfaced to the treasurer.
type ReconIssueView struct {
	Kind        string
	InvoiceID   string
	StudentName string
	Expected    int64
	Actual      int64
	Detail      string
}

// ReconView is the daily reconciliation alert (FR-FIN-03).
type ReconView struct {
	Balanced     bool
	Date         string
	InvoiceCount int
	LedgerCount  int
	Issues       []ReconIssueView
}

type FeeTariffView struct {
	Type       string
	MajorCode  string
	GradeLevel string
	Amount     int
	DueDay     int
}

type ClassOptionView struct {
	ID   string
	Name string
}

// NilaiRowView is one reproducible score component shown to a student.
type NilaiRowView struct {
	Kind  string
	Score int
	Date  string
}

// RaporWeightsView is the editable 360° weighting on the admin e-Rapor tab.
type RaporWeightsView struct {
	CBT        int
	Quiz       int
	Attitude   int
	Attendance int
}

// RaporPage backs the /admin/rapor/{studentID} page (FR-AKD-07).
type RaporPage struct {
	Shell       RoleShell
	StudentName string
	Version     string
	GeneratedAt string
	ReproHash   string
	Holistic    float64
	Rows        []NilaiRowView
}

// AuditEntryView is one row in the admin/headmaster audit viewer (FR-OPS-05).
type AuditEntryView struct {
	ActorID   string
	Role      string
	Action    string
	Detail    string
	CreatedAt string
}

// AuditPage backs the /audit page.
type AuditPage struct {
	Shell   RoleShell
	Entries []AuditEntryView
}

// InboxEntryView is one notification in the in-app inbox (FR-OPS-04).
type InboxEntryView struct {
	Message   string
	Status    string
	CreatedAt string
}

// InboxPage backs the /inbox page.
type InboxPage struct {
	Shell   RoleShell
	Entries []InboxEntryView
}

type TeacherPortalPage struct {
	Shell            RoleShell
	Tab              string
	HomeroomClass    string
	ActiveClass      string
	SelectedClassID  string
	SelectedSchedule string
	SelectedSubject  string
	Classes          []ClassOptionView
	Subjects         []string
	TodaySchedules   []ScheduleView
	ActiveStudent    StudentView
	CbtScore         int
	Journal          JournalView
	TeacherNotes     string
	AiSmartNotes     string
	Attendances      []AttendanceRowView
	ExamQuestions    []ExamQuestionView
	ProctorStudents  []ProctorSessionView
	ExamResetLogs    []ExamResetLogView
	PklLogs          []PklLogView
	PklJournals      []PklJournalView
	Assignments      []AssignmentView
	TaskSubmissions  []TaskSubmissionView
}

// StudentOption is one row of a picker; the value is the student ID, never the
// display name, so a sanction lands on exactly one student.
type StudentOption struct {
	ID    string
	Name  string
	Class string
}

type DisciplinePortalPage struct {
	Shell               RoleShell
	Tab                 string
	Students            []StudentOption
	Violations          []ViolationView
	PeerReports         []PeerReportView
	Consultations       []ConsultationView
	CounselingSessions  []CounselingView
	TransformationScore string
	TransformationTrend string
	RecoveredCount      int
	ActiveCount         int
	LetterArchive       []LetterView
}

// PendingLeaveView is one parent leave request waiting for piket verification.
type PendingLeaveView struct {
	ID          string
	StudentName string
	ClassName   string
	LeaveType   string
	LeaveDate   string
	Note        string
	CreatedAt   string
}

type PiketPortalPage struct {
	Shell          RoleShell
	Classrooms     []PiketClassroomView
	TodaySchedules []ScheduleView
	Assignments    []SubstituteAssignmentView
	GateLogs       []GateLogView
	Teachers       []TeacherImpactView
	PendingLeaves  []PendingLeaveView
}

type AccountView struct {
	ID          string
	Identifier  string
	FullName    string
	Role        string
	RoleLabel   string
	Phone       string
	Active      bool
	IsSelf      bool
	TOTPEnabled bool
	StudentName string
}

type AcademicYearView struct {
	ID        string
	Label     string
	Semester  string
	StartDate string
	EndDate   string
	Active    bool
}

type ClassroomView struct {
	ID           string
	Name         string
	GradeLevel   int
	MajorCode    string
	MajorName    string
	HomeroomID   string
	HomeroomName string
	StudentCount int
}

type ScheduleView struct {
	ID          string
	ClassroomID string
	ClassName   string
	SubjectID   string
	TeacherID   string
	TeacherName string
	DayName     string
	StartTime   string
	EndTime     string
	RoomName    string
}

type RolloverRowView struct {
	ClassID           string
	ClassName         string
	GradeLevel        int
	MajorCode         string
	StudentCount      int
	Targets           []ClassroomView
	SuggestedTargetID string
	Graduate          bool
}

type OnboardingStep struct {
	Label  string
	Detail string
	Done   bool
	Href   string
}

type AdminTuPortalPage struct {
	Shell           RoleShell
	Tab             string
	Section         string
	Query           string
	Page            int
	PageCount       int
	StudentTotal    int
	StudentRows     []StudentDirectoryView
	TeacherProfiles []TeacherProfileView
	Students        []StudentView
	Majors          []MajorView
	SchoolProfile   SchoolProfileView
	MajorMasters    []MajorView
	Subjects        []SubjectView
	Teachers        []TeacherImpactView
	Documents       []StudentDocView
	Letters         []LetterView
	DapodikLogs     []DapodikLogView
	AcademicYear    string
	RaporWeights    RaporWeightsView
	PklPlacements   []PklPlacementView
	BkkJobs         []BkkJobView
	BkkApps         []BkkAppView
	Accounts        []AccountView
	AcademicYears   []AcademicYearView
	Classrooms      []ClassroomView
	Schedules       []ScheduleView
	RolloverRows    []RolloverRowView
	RolloverYears   []AcademicYearView
	RolloverReady   bool
	Onboarding      []OnboardingStep
	OnboardingDone  bool
}

type StudentDirectoryView struct {
	ID            string
	UserID        string
	NISN          string
	FullName      string
	ClassroomName string
	ClassroomID   string
	MajorCode     string
	ParentName    string
	ParentPhone   string
	IsAlumni      bool
	AccountActive bool
}

type TeacherProfileView struct {
	UserID     string
	FullName   string
	Identifier string
	NIP        string
	Phone      string
	Active     bool
}

type HeadmasterPortalPage struct {
	Shell               RoleShell
	Teachers            []TeacherImpactView
	ReversalRequests    []ReversalRequestView
	CounselingSessions  []CounselingView
	TransformationScore string
	TransformationTrend string
	ActiveOTP           string
	AiAdvice            string
	LastSignatureType   string
	LastSignatureHash   string
	LastSignatureAt     string
	SLA                 SLARecapView
	TeacherCount        int
}

// SLARecapView is the peer-report triage SLA summary for the headmaster.
type SLARecapView struct {
	Total    int
	Breached int
	Urgent   int
}

type BugReportView struct {
	ID             string
	ReporterUserID string
	ReporterName   string
	ReporterRole   string
	Category       string
	CategoryLabel  string
	Title          string
	Description    string
	PageURL        string
	Severity       string
	SeverityClass  string
	Status         string
	StatusClass    string
	DeveloperNotes string
	CreatedAt      string
}

type ExamResetLogView struct {
	ID          string
	StudentID   string
	StudentName string
	SubjectID   string
	ProctorName string
	Reason      string
	IsBulk      bool
	CreatedAt   string
}

type DeveloperPortalPage struct {
	Shell             RoleShell
	Tab               string
	BugStatusFilter   string
	TotalBugs         int
	OpenBugs          int
	InvestigatingBugs int
	ResolvedBugs      int
	BugReports        []BugReportView
	ExamResetLogs     []ExamResetLogView
	Env               string
	DatabaseOK        bool
	RedisOK           bool
	CheckedAt         string
}

type ContactPage struct {
	Shell            RoleShell
	ReporterName     string
	ReporterEmail    string
	ReporterRole     string
	RefererURL       string
	SuccessMsg       string
	ErrorMsg         string
	SchoolPhone      string
	SchoolEmail      string
	SchoolAddress    string
	WhatsAppAsk      string
	WhatsAppRegister string
}
