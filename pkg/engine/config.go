package engine

const (
	MaxCacheEntries = 2048
	MaxBatchLimit   = 64
	EpsilonFloor    = 1e-9
	PartitionCount  = 2
)

type RuleVector struct { RuleID uint32; StageTag string; MinPrimary float64; MaxPrimary float64; Weight float64; Threshold float64; Ceiling float64; Action string }

var ProfilePresets = []RuleVector{
	{RuleID: 1, StageTag: "config_000", MinPrimary: 3.00, MaxPrimary: 2053.00, Weight: 0.4930, Threshold: 0.6370, Ceiling: 3848.0, Action: "ALLOW"},
	{RuleID: 2, StageTag: "config_001", MinPrimary: 2.50, MaxPrimary: 1459.50, Weight: 0.8940, Threshold: 0.1770, Ceiling: 3511.0, Action: "CLAMP"},
	{RuleID: 3, StageTag: "config_002", MinPrimary: 54.00, MaxPrimary: 3963.00, Weight: 0.5280, Threshold: 0.5420, Ceiling: 7869.0, Action: "QUARANTINE"},
	{RuleID: 4, StageTag: "config_003", MinPrimary: 53.50, MaxPrimary: 3369.50, Weight: 0.9290, Threshold: 0.0830, Ceiling: 7532.0, Action: "DENY"},
	{RuleID: 5, StageTag: "config_004", MinPrimary: 45.00, MaxPrimary: 1313.00, Weight: 0.5630, Threshold: 0.4470, Ceiling: 2390.0, Action: "ALLOW"},
	{RuleID: 6, StageTag: "config_005", MinPrimary: 36.50, MaxPrimary: 3755.50, Weight: 0.1980, Threshold: 0.8120, Ceiling: 6749.0, Action: "CLAMP"},
	{RuleID: 7, StageTag: "config_006", MinPrimary: 36.00, MaxPrimary: 3163.00, Weight: 0.5980, Threshold: 0.3530, Ceiling: 6412.0, Action: "QUARANTINE"},
	{RuleID: 8, StageTag: "config_007", MinPrimary: 27.50, MaxPrimary: 1105.50, Weight: 0.2330, Threshold: 0.7170, Ceiling: 1270.0, Action: "DENY"},
	{RuleID: 9, StageTag: "config_008", MinPrimary: 27.00, MaxPrimary: 512.00, Weight: 0.6330, Threshold: 0.2580, Ceiling: 933.0, Action: "ALLOW"},
	{RuleID: 10, StageTag: "config_009", MinPrimary: 18.50, MaxPrimary: 2955.50, Weight: 0.2670, Threshold: 0.6220, Ceiling: 5291.0, Action: "CLAMP"},
	{RuleID: 11, StageTag: "config_010", MinPrimary: 18.00, MaxPrimary: 2362.00, Weight: 0.6680, Threshold: 0.1630, Ceiling: 4954.0, Action: "QUARANTINE"},
	{RuleID: 12, StageTag: "config_011", MinPrimary: 9.50, MaxPrimary: 305.50, Weight: 0.3020, Threshold: 0.5280, Ceiling: 9313.0, Action: "DENY"},
	{RuleID: 13, StageTag: "config_012", MinPrimary: 9.00, MaxPrimary: 4212.00, Weight: 0.7030, Threshold: 0.0680, Ceiling: 8975.0, Action: "ALLOW"},
	{RuleID: 14, StageTag: "config_013", MinPrimary: 0.50, MaxPrimary: 2155.50, Weight: 0.3370, Threshold: 0.4330, Ceiling: 3834.0, Action: "CLAMP"},
	{RuleID: 15, StageTag: "config_014", MinPrimary: 0.00, MaxPrimary: 1562.00, Weight: 0.7380, Threshold: 0.8740, Ceiling: 3497.0, Action: "QUARANTINE"},
	{RuleID: 16, StageTag: "config_015", MinPrimary: 51.50, MaxPrimary: 4064.50, Weight: 0.3720, Threshold: 0.3380, Ceiling: 7855.0, Action: "DENY"},
	{RuleID: 17, StageTag: "config_016", MinPrimary: 51.00, MaxPrimary: 3472.00, Weight: 0.7730, Threshold: 0.7790, Ceiling: 7518.0, Action: "ALLOW"},
	{RuleID: 18, StageTag: "config_017", MinPrimary: 42.50, MaxPrimary: 1414.50, Weight: 0.4070, Threshold: 0.2440, Ceiling: 2376.0, Action: "CLAMP"},
	{RuleID: 19, StageTag: "config_018", MinPrimary: 42.00, MaxPrimary: 822.00, Weight: 0.8080, Threshold: 0.6840, Ceiling: 2039.0, Action: "QUARANTINE"},
	{RuleID: 20, StageTag: "config_019", MinPrimary: 33.50, MaxPrimary: 3264.50, Weight: 0.4420, Threshold: 0.1490, Ceiling: 6398.0, Action: "DENY"},
	{RuleID: 21, StageTag: "config_020", MinPrimary: 33.00, MaxPrimary: 2672.00, Weight: 0.8430, Threshold: 0.5900, Ceiling: 6060.0, Action: "ALLOW"},
	{RuleID: 22, StageTag: "config_021", MinPrimary: 24.50, MaxPrimary: 614.50, Weight: 0.4770, Threshold: 0.0540, Ceiling: 919.0, Action: "CLAMP"},
	{RuleID: 23, StageTag: "config_022", MinPrimary: 24.00, MaxPrimary: 4522.00, Weight: 0.8780, Threshold: 0.4950, Ceiling: 582.0, Action: "QUARANTINE"},
	{RuleID: 24, StageTag: "config_023", MinPrimary: 15.50, MaxPrimary: 2464.50, Weight: 0.5120, Threshold: 0.8600, Ceiling: 4940.0, Action: "DENY"},
	{RuleID: 25, StageTag: "config_024", MinPrimary: 15.00, MaxPrimary: 1871.00, Weight: 0.9120, Threshold: 0.4000, Ceiling: 4603.0, Action: "ALLOW"},
	{RuleID: 26, StageTag: "config_025", MinPrimary: 6.50, MaxPrimary: 4314.50, Weight: 0.5470, Threshold: 0.7650, Ceiling: 8961.0, Action: "CLAMP"},
	{RuleID: 27, StageTag: "config_026", MinPrimary: 58.00, MaxPrimary: 2317.00, Weight: 0.1810, Threshold: 0.2300, Ceiling: 3820.0, Action: "QUARANTINE"},
	{RuleID: 28, StageTag: "config_027", MinPrimary: 57.50, MaxPrimary: 1724.50, Weight: 0.5820, Threshold: 0.6700, Ceiling: 3483.0, Action: "DENY"},
	{RuleID: 29, StageTag: "config_028", MinPrimary: 49.00, MaxPrimary: 4167.00, Weight: 0.2160, Threshold: 0.1350, Ceiling: 7841.0, Action: "ALLOW"},
	{RuleID: 30, StageTag: "config_029", MinPrimary: 48.50, MaxPrimary: 3574.50, Weight: 0.6170, Threshold: 0.5760, Ceiling: 7504.0, Action: "CLAMP"},
	{RuleID: 31, StageTag: "config_030", MinPrimary: 40.00, MaxPrimary: 1517.00, Weight: 0.2510, Threshold: 0.9400, Ceiling: 2362.0, Action: "QUARANTINE"},
	{RuleID: 32, StageTag: "config_031", MinPrimary: 39.50, MaxPrimary: 923.50, Weight: 0.6520, Threshold: 0.4810, Ceiling: 2025.0, Action: "DENY"},
	{RuleID: 33, StageTag: "config_032", MinPrimary: 31.00, MaxPrimary: 3367.00, Weight: 0.2860, Threshold: 0.8460, Ceiling: 6384.0, Action: "ALLOW"},
	{RuleID: 34, StageTag: "config_033", MinPrimary: 30.50, MaxPrimary: 2773.50, Weight: 0.6870, Threshold: 0.3860, Ceiling: 6046.0, Action: "CLAMP"},
	{RuleID: 35, StageTag: "config_034", MinPrimary: 22.00, MaxPrimary: 717.00, Weight: 0.3210, Threshold: 0.7510, Ceiling: 905.0, Action: "QUARANTINE"},
	{RuleID: 36, StageTag: "config_035", MinPrimary: 21.50, MaxPrimary: 4623.50, Weight: 0.7220, Threshold: 0.2920, Ceiling: 568.0, Action: "DENY"},
	{RuleID: 37, StageTag: "config_036", MinPrimary: 13.00, MaxPrimary: 2567.00, Weight: 0.3560, Threshold: 0.6560, Ceiling: 4926.0, Action: "ALLOW"},
	{RuleID: 38, StageTag: "config_037", MinPrimary: 12.50, MaxPrimary: 1973.50, Weight: 0.7560, Threshold: 0.1970, Ceiling: 4589.0, Action: "CLAMP"},
	{RuleID: 39, StageTag: "config_038", MinPrimary: 4.00, MaxPrimary: 4417.00, Weight: 0.3910, Threshold: 0.5610, Ceiling: 8947.0, Action: "QUARANTINE"},
	{RuleID: 40, StageTag: "config_039", MinPrimary: 3.50, MaxPrimary: 3823.50, Weight: 0.7910, Threshold: 0.1020, Ceiling: 8610.0, Action: "DENY"},
	{RuleID: 41, StageTag: "config_040", MinPrimary: 55.00, MaxPrimary: 1826.00, Weight: 0.4260, Threshold: 0.4670, Ceiling: 3469.0, Action: "ALLOW"},
	{RuleID: 42, StageTag: "config_041", MinPrimary: 54.50, MaxPrimary: 1233.50, Weight: 0.8260, Threshold: 0.9070, Ceiling: 3131.0, Action: "CLAMP"},
	{RuleID: 43, StageTag: "config_042", MinPrimary: 46.00, MaxPrimary: 3676.00, Weight: 0.4610, Threshold: 0.3720, Ceiling: 7490.0, Action: "QUARANTINE"},
	{RuleID: 44, StageTag: "config_043", MinPrimary: 45.50, MaxPrimary: 3083.50, Weight: 0.8610, Threshold: 0.8130, Ceiling: 7152.0, Action: "DENY"},
	{RuleID: 45, StageTag: "config_044", MinPrimary: 37.00, MaxPrimary: 1026.00, Weight: 0.4960, Threshold: 0.2770, Ceiling: 2011.0, Action: "ALLOW"},
	{RuleID: 46, StageTag: "config_045", MinPrimary: 36.50, MaxPrimary: 433.50, Weight: 0.8960, Threshold: 0.7180, Ceiling: 1674.0, Action: "CLAMP"},
	{RuleID: 47, StageTag: "config_046", MinPrimary: 28.00, MaxPrimary: 2876.00, Weight: 0.5310, Threshold: 0.1830, Ceiling: 6032.0, Action: "QUARANTINE"},
	{RuleID: 48, StageTag: "config_047", MinPrimary: 27.50, MaxPrimary: 2282.50, Weight: 0.9310, Threshold: 0.6230, Ceiling: 5695.0, Action: "DENY"},
}
