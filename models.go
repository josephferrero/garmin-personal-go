package garmin

import "encoding/json"

// ActivityType represents a simplified Garmin activity type descriptor.
type ActivityType struct {
	TypeID       int             `json:"typeId"`
	TypeKey      string          `json:"typeKey"`
	ParentTypeID int             `json:"parentTypeId"`
	IsHidden     bool            `json:"isHidden"`
	Raw          json.RawMessage `json:"-"`
}

// ActivityTypeTag is the nested activity type object embedded in activity summaries.
type ActivityTypeTag struct {
	TypeID       int    `json:"typeId"`
	TypeKey      string `json:"typeKey"`
	ParentTypeID int    `json:"parentTypeId"`
}

// ActivitySummary represents an item from the activity search endpoint.
type ActivitySummary struct {
	ActivityID      int64           `json:"activityId"`
	ActivityName    string          `json:"activityName"`
	StartTimeLocal  string          `json:"startTimeLocal"`
	StartTimeGMT    string          `json:"startTimeGMT"`
	ActivityType    ActivityTypeTag `json:"activityType"`
	Duration        float64         `json:"duration"`
	ElapsedDuration float64         `json:"elapsedDuration"`
	Distance        float64         `json:"distance"`
	ElevationGain   float64         `json:"elevationGain"`
	ElevationLoss   float64         `json:"elevationLoss"`
	AverageHR       float64         `json:"averageHR"`
	MaxHR           float64         `json:"maxHR"`
	Calories        float64         `json:"calories"`
	AverageSpeed    float64         `json:"averageSpeed"`
	MaxSpeed        float64         `json:"maxSpeed"`
	HasPolyline     bool            `json:"hasPolyline"`
	LocationName    string          `json:"locationName"`
	HRTimeInZone1   float64         `json:"hrTimeInZone_1"`
	HRTimeInZone2   float64         `json:"hrTimeInZone_2"`
	HRTimeInZone3   float64         `json:"hrTimeInZone_3"`
	HRTimeInZone4   float64         `json:"hrTimeInZone_4"`
	HRTimeInZone5   float64         `json:"hrTimeInZone_5"`
	Raw             json.RawMessage `json:"-"`
}

// ActivityDetail represents full details for a single activity.
type ActivityDetail struct {
	ActivityID      int64           `json:"activityId"`
	ActivityName    string          `json:"activityName"`
	Description     string          `json:"description"`
	ActivityTypeDTO ActivityTypeTag `json:"activityTypeDTO"`
	SummaryDTO      struct {
		StartTimeLocal string  `json:"startTimeLocal"`
		StartTimeGMT   string  `json:"startTimeGMT"`
		Duration       float64 `json:"duration"`
		Distance       float64 `json:"distance"`
		ElevationGain  float64 `json:"elevationGain"`
		ElevationLoss  float64 `json:"elevationLoss"`
		AverageHR      float64 `json:"averageHR"`
		MaxHR          float64 `json:"maxHR"`
		Calories       float64 `json:"calories"`
		AverageSpeed   float64 `json:"averageSpeed"`
	} `json:"summaryDTO"`
	Raw json.RawMessage `json:"-"`
}

// ActivityWorkout represents a workout linked to an activity.
type ActivityWorkout struct {
	WorkoutID   int64           `json:"workoutId"`
	WorkoutName string          `json:"workoutName"`
	Description string          `json:"description"`
	Raw         json.RawMessage `json:"-"`
}

// WellnessActivitySummary represents a wellness activity rollup in a date range.
type WellnessActivitySummary struct {
	CalendarDate    string          `json:"calendarDate"`
	ActivityType    string          `json:"activityType"`
	DurationSeconds int             `json:"durationInSeconds"`
	DistanceMeters  float64         `json:"distanceInMeters"`
	Calories        float64         `json:"activeKilocalories"`
	Raw             json.RawMessage `json:"-"`
}

// HeartRateZone represents a configured heart rate zone entry.
type HeartRateZone struct {
	TrainingMethod string          `json:"trainingMethod"`
	Sport          string          `json:"sport"`
	RestingHR      int             `json:"restingHeartRateUsed"`
	MaxHR          int             `json:"maxHeartRateUsed"`
	LactateHR      int             `json:"lactateThresholdHeartRateUsed"`
	Zone1Floor     int             `json:"zone1Floor"`
	Zone2Floor     int             `json:"zone2Floor"`
	Zone3Floor     int             `json:"zone3Floor"`
	Zone4Floor     int             `json:"zone4Floor"`
	Zone5Floor     int             `json:"zone5Floor"`
	Raw            json.RawMessage `json:"-"`
}

// FitnessAge holds user fitness age metrics for a calendar date.
type FitnessAge struct {
	CalendarDate       string          `json:"calendarDate"`
	ChronologicalAge   float64         `json:"chronologicalAge"`
	FitnessAge         float64         `json:"fitnessAge"`
	AchievableAge      float64         `json:"achievableFitnessAge"`
	PreviousFitnessAge float64         `json:"previousFitnessAge"`
	Raw                json.RawMessage `json:"-"`
}

// WeightGoal holds an effective weight goal entry.
type WeightGoal struct {
	StartDate  string          `json:"startDate"`
	EndDate    string          `json:"endDate"`
	GoalWeight float64         `json:"goalWeight"`
	Raw        json.RawMessage `json:"-"`
}

// HRVBaseline holds Garmin's personalized HRV baseline bounds.
type HRVBaseline struct {
	LowUpper    float64 `json:"lowUpper"`
	BalancedLow float64 `json:"balancedLow"`
	BalancedHi  float64 `json:"balancedUpper"`
	MarkerValue float64 `json:"markerValue"`
	LowBalanced float64 `json:"lowBalanced"`
	UpperBound  float64 `json:"upperBound"`
}

// HRVSummary holds daily HRV status and overnight average.
type HRVSummary struct {
	CalendarDate  string          `json:"calendarDate"`
	WeeklyAvg     float64         `json:"weeklyAvg"`
	LastNightAvg  float64         `json:"lastNightAvg"`
	LastNight5Min float64         `json:"lastNight5MinHigh"`
	Status        string          `json:"status"`
	Baseline      *HRVBaseline    `json:"baseline"`
	Raw           json.RawMessage `json:"-"`
}

// HRVReading is an individual 5-minute overnight HRV reading.
type HRVReading struct {
	HRVValue         float64 `json:"hrvValue"`
	ReadingTimeGMT   string  `json:"readingTimeGMT"`
	ReadingTimeLocal string  `json:"readingTimeLocal"`
}

// HRVDay holds full overnight HRV details for a single calendar date.
type HRVDay struct {
	HRVSummary  HRVSummary      `json:"hrvSummary"`
	HRVReadings []HRVReading    `json:"hrvReadings"`
	Raw         json.RawMessage `json:"-"`
}

// HRVRangeResponse holds HRV summaries across a date range.
type HRVRangeResponse struct {
	HRVSummaries []HRVSummary    `json:"hrvSummaries"`
	Raw          json.RawMessage `json:"-"`
}

// MaxMETEntry holds daily VO2 max / Max MET values.
type MaxMETEntry struct {
	CalendarDate string          `json:"calendarDate"`
	Generic      *MaxMETValues   `json:"generic"`
	Cycling      *MaxMETValues   `json:"cycling"`
	Raw          json.RawMessage `json:"-"`
}

// MaxMETValues represents VO2 max and fitness level metrics.
type MaxMETValues struct {
	VO2MaxPrecise float64 `json:"vo2MaxPreciseValue"`
	VO2Max        float64 `json:"vo2MaxValue"`
	MaxMET        float64 `json:"maxMet"`
	FitnessAge    int     `json:"fitnessAge"`
}

// FoodLog holds nutrition logs for a date.
type FoodLog struct {
	CalendarDate string          `json:"calendarDate"`
	Raw          json.RawMessage `json:"-"`
}

// DailySleepDTO holds nightly sleep timings, stages, and scores.
type DailySleepDTO struct {
	CalendarDate       string  `json:"calendarDate"`
	SleepTimeSeconds   int     `json:"sleepTimeSeconds"`
	DeepSleepSeconds   int     `json:"deepSleepSeconds"`
	LightSleepSeconds  int     `json:"lightSleepSeconds"`
	REMSleepSeconds    int     `json:"remSleepSeconds"`
	AwakeSleepSeconds  int     `json:"awakeSleepSeconds"`
	SleepStartGMT      int64   `json:"sleepStartTimestampGMT"`
	SleepEndGMT        int64   `json:"sleepEndTimestampGMT"`
	SleepStartLocal    int64   `json:"sleepStartTimestampLocal"`
	SleepEndLocal      int64   `json:"sleepEndTimestampLocal"`
	AverageRespiration float64 `json:"averageRespirationValue"`
	AverageSpO2        float64 `json:"averageSpO2Value"`
	RestingHeartRate   int     `json:"restingHeartRate"`
	AvgOvernightHR     float64 `json:"avgHeartRate"`
	SleepScores        struct {
		Overall struct {
			Value        int    `json:"value"`
			QualifierKey string `json:"qualifierKey"`
		} `json:"overall"`
	} `json:"sleepScores"`
}

// DailySleep holds detailed sleep metrics for a single day.
type DailySleep struct {
	DailySleepDTO    DailySleepDTO   `json:"dailySleepDTO"`
	RestingHeartRate int             `json:"restingHeartRate"`
	Raw              json.RawMessage `json:"-"`
}

// SleepSummary represents an entry returned by dailySleepSummariesByDate.
// Depending on the Garmin API version, fields may sit at top-level or inside DailySleepDTO.
type SleepSummary struct {
	CalendarDate       string          `json:"calendarDate"`
	SleepTimeSeconds   int             `json:"sleepTimeSeconds"`
	DeepSleepSeconds   int             `json:"deepSleepSeconds"`
	LightSleepSeconds  int             `json:"lightSleepSeconds"`
	REMSleepSeconds    int             `json:"remSleepSeconds"`
	AwakeSleepSeconds  int             `json:"awakeSleepSeconds"`
	SleepStartLocal    int64           `json:"sleepStartTimestampLocal"`
	SleepEndLocal      int64           `json:"sleepEndTimestampLocal"`
	AverageRespiration float64         `json:"averageRespirationValue"`
	AvgOvernightHR     float64         `json:"avgHeartRate"`
	RestingHeartRate   int             `json:"restingHeartRate"`
	DailySleepDTO      *DailySleepDTO  `json:"dailySleepDTO,omitempty"`
	Raw                json.RawMessage `json:"-"`
}

// Normalized returns a flattened DailySleepDTO from either top-level fields or nested DailySleepDTO.
func (s SleepSummary) Normalized() DailySleepDTO {
	if s.DailySleepDTO != nil {
		dto := *s.DailySleepDTO
		if dto.CalendarDate == "" {
			dto.CalendarDate = s.CalendarDate
		}
		if dto.RestingHeartRate == 0 {
			dto.RestingHeartRate = s.RestingHeartRate
		}
		return dto
	}
	return DailySleepDTO{
		CalendarDate:       s.CalendarDate,
		SleepTimeSeconds:   s.SleepTimeSeconds,
		DeepSleepSeconds:   s.DeepSleepSeconds,
		LightSleepSeconds:  s.LightSleepSeconds,
		REMSleepSeconds:    s.REMSleepSeconds,
		AwakeSleepSeconds:  s.AwakeSleepSeconds,
		SleepStartLocal:    s.SleepStartLocal,
		SleepEndLocal:      s.SleepEndLocal,
		AverageRespiration: s.AverageRespiration,
		AvgOvernightHR:     s.AvgOvernightHR,
		RestingHeartRate:   s.RestingHeartRate,
	}
}

// WeightEntry represents a body composition / weight measurement.
// Note: Garmin typically reports weight in grams in some endpoints and kg in others.
type WeightEntry struct {
	SamplePK     int64           `json:"samplePk"`
	CalendarDate string          `json:"calendarDate"`
	WeightGrams  float64         `json:"weight"`
	BMI          float64         `json:"bmi"`
	BodyFatPct   float64         `json:"bodyFat"`
	MuscleMass   float64         `json:"muscleMass"`
	Raw          json.RawMessage `json:"-"`
}

// WeightRangeResponse holds weight entries returned by weight/range or weight/all.
type WeightRangeResponse struct {
	StartDate          string          `json:"startDate"`
	EndDate            string          `json:"endDate"`
	DateWeightList     []WeightEntry   `json:"dateWeightList"`
	DailyWeightSummary []WeightEntry   `json:"dailyWeightSummaries"`
	Raw                json.RawMessage `json:"-"`
}

// DailySummary represents a single-day user summary.
type DailySummary struct {
	CalendarDate             string          `json:"calendarDate"`
	TotalSteps               int             `json:"totalSteps"`
	TotalKilocalories        float64         `json:"totalKilocalories"`
	ActiveKilocalories       float64         `json:"activeKilocalories"`
	RestingHeartRate         int             `json:"restingHeartRate"`
	MinHeartRate             int             `json:"minHeartRate"`
	MaxHeartRate             int             `json:"maxHeartRate"`
	AverageStressLevel       int             `json:"averageStressLevel"`
	MaxStressLevel           int             `json:"maxStressLevel"`
	BodyBatteryHighestValue  int             `json:"bodyBatteryHighestValue"`
	BodyBatteryLowestValue   int             `json:"bodyBatteryLowestValue"`
	BodyBatteryChargedValue  int             `json:"bodyBatteryChargedValue"`
	BodyBatteryDrainedValue  int             `json:"bodyBatteryDrainedValue"`
	ModerateIntensityMinutes int             `json:"moderateIntensityMinutes"`
	VigorousIntensityMinutes int             `json:"vigorousIntensityMinutes"`
	Raw                      json.RawMessage `json:"-"`
}

// DailySummaryV2 represents a day entry returned by /usersummary-service/v2/dailysummaries.
type DailySummaryV2 struct {
	CalendarDate string `json:"calendarDate"`
	Movement     struct {
		Steps struct {
			Value int `json:"value"`
		} `json:"steps"`
	} `json:"movement"`
	HeartRate struct {
		RestingValue int `json:"restingValue"`
		MinValue     int `json:"minValue"`
		MaxValue     int `json:"maxValue"`
	} `json:"heartRate"`
	Stress struct {
		AvgLevel int `json:"avgLevel"`
		MaxLevel int `json:"maxLevel"`
	} `json:"stress"`
	BodyBattery struct {
		MaxValue     int `json:"maxValue"`
		MinValue     int `json:"minValue"`
		ChargedValue int `json:"chargedValue"`
		DrainedValue int `json:"drainedValue"`
	} `json:"bodyBattery"`
	IntensityMinutes struct {
		Moderate int `json:"moderate"`
		Vigorous int `json:"vigorous"`
	} `json:"intensityMinutes"`
	Raw json.RawMessage `json:"-"`
}

// DailySummariesV2Response wraps the v2 daily summaries response envelope.
type DailySummariesV2Response struct {
	Data []DailySummaryV2 `json:"data"`
	Raw  json.RawMessage  `json:"-"`
}

// StepsDaily holds daily step totals.
type StepsDaily struct {
	CalendarDate string          `json:"calendarDate"`
	TotalSteps   int             `json:"totalSteps"`
	StepGoal     int             `json:"stepGoal"`
	TotalDistM   float64         `json:"totalDistance"`
	Raw          json.RawMessage `json:"-"`
}

// StressDaily holds daily stress metrics.
type StressDaily struct {
	CalendarDate       string          `json:"calendarDate"`
	OverallStressLevel int             `json:"overallStressLevel"`
	RestStressDuration int             `json:"restStressDuration"`
	LowStressDuration  int             `json:"lowStressDuration"`
	MedStressDuration  int             `json:"mediumStressDuration"`
	HighStressDuration int             `json:"highStressDuration"`
	Raw                json.RawMessage `json:"-"`
}

// HydrationDaily holds daily fluid intake metrics.
type HydrationDaily struct {
	CalendarDate string          `json:"calendarDate"`
	ValueInML    float64         `json:"valueInML"`
	GoalInML     float64         `json:"goalInML"`
	Raw          json.RawMessage `json:"-"`
}

// BodyBatteryReport holds daily Body Battery charge/drain reports.
type BodyBatteryReport struct {
	Date         string          `json:"date"`
	CalendarDate string          `json:"calendarDate"`
	Charged      int             `json:"charged"`
	Drained      int             `json:"drained"`
	Highest      int             `json:"highestValue"`
	Lowest       int             `json:"lowestValue"`
	Raw          json.RawMessage `json:"-"`
}

// DailyHeartRate holds continuous heart rate samples for a calendar date.
type DailyHeartRate struct {
	CalendarDate     string          `json:"calendarDate"`
	RestingHeartRate int             `json:"restingHeartRate"`
	MinHeartRate     int             `json:"minHeartRate"`
	MaxHeartRate     int             `json:"maxHeartRate"`
	HeartRateValues  [][]any         `json:"heartRateValues"`
	Raw              json.RawMessage `json:"-"`
}

// SpO2Acclimation holds pulse oximetry / acclimation data for a calendar date.
type SpO2Acclimation struct {
	CalendarDate    string          `json:"calendarDate"`
	AverageSpO2     float64         `json:"averageSpO2"`
	LowestSpO2      float64         `json:"lowestSpO2"`
	LatestSpO2      float64         `json:"latestSpO2"`
	AverageAltitude float64         `json:"averageAltitude"`
	Raw             json.RawMessage `json:"-"`
}

// MenstrualCycleSummary holds menstrual cycle summary data for a date.
type MenstrualCycleSummary struct {
	CalendarDate string          `json:"calendarDate"`
	CycleDay     int             `json:"cycleDay"`
	CurrentPhase int             `json:"currentPhase"`
	Raw          json.RawMessage `json:"-"`
}

// MenstrualCycleDayView holds detailed menstrual cycle day view data.
type MenstrualCycleDayView struct {
	CalendarDate string          `json:"calendarDate"`
	Raw          json.RawMessage `json:"-"`
}
