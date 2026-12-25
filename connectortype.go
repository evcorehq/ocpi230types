package ocpi230types

import "fmt"

// Compile-time interface verification.
var _ fmt.Stringer = ConnectorType("")

// ConnectorType is the OCPI 2.3.0 OpenEnum ConnectorType: "The socket or plug
// standard of the charging point."
//
// A party can send a value that the spec does not list. IsKnown tells the two
// apart.
//
// Spec: OCPI 2.3.0 Edition 2, Locations, ConnectorType OpenEnum.
type ConnectorType string

// The values of [ConnectorType] that OCPI 2.3.0 Edition 2 lists in Locations,
// ConnectorType OpenEnum.
const (
	// ConnectorTypeChademo is "CHADEMO": "The connector type is CHAdeMO, DC".
	ConnectorTypeChademo ConnectorType = "CHADEMO"
	// ConnectorTypeChaoji is "CHAOJI": "The ChaoJi connector. The new
	// generation charging connector, harmonized between CHAdeMO and GB/T.
	// DC."
	ConnectorTypeChaoji ConnectorType = "CHAOJI"
	// ConnectorTypeDomesticA is "DOMESTIC_A": "Standard/Domestic household,
	// type "A", NEMA 1-15, 2 pins".
	ConnectorTypeDomesticA ConnectorType = "DOMESTIC_A"
	// ConnectorTypeDomesticB is "DOMESTIC_B": "Standard/Domestic household,
	// type "B", NEMA 5-15, 3 pins".
	ConnectorTypeDomesticB ConnectorType = "DOMESTIC_B"
	// ConnectorTypeDomesticC is "DOMESTIC_C": "Standard/Domestic household,
	// type "C", CEE 7/17, 2 pins".
	ConnectorTypeDomesticC ConnectorType = "DOMESTIC_C"
	// ConnectorTypeDomesticD is "DOMESTIC_D": "Standard/Domestic household,
	// type "D", 3 pin".
	ConnectorTypeDomesticD ConnectorType = "DOMESTIC_D"
	// ConnectorTypeDomesticE is "DOMESTIC_E": "Standard/Domestic household,
	// type "E", CEE 7/5 3 pins".
	ConnectorTypeDomesticE ConnectorType = "DOMESTIC_E"
	// ConnectorTypeDomesticF is "DOMESTIC_F": "Standard/Domestic household,
	// type "F", CEE 7/4, Schuko, 3 pins".
	ConnectorTypeDomesticF ConnectorType = "DOMESTIC_F"
	// ConnectorTypeDomesticG is "DOMESTIC_G": "Standard/Domestic household,
	// type "G", BS 1363, Commonwealth, 3 pins".
	ConnectorTypeDomesticG ConnectorType = "DOMESTIC_G"
	// ConnectorTypeDomesticH is "DOMESTIC_H": "Standard/Domestic household,
	// type "H", SI-32, 3 pins".
	ConnectorTypeDomesticH ConnectorType = "DOMESTIC_H"
	// ConnectorTypeDomesticI is "DOMESTIC_I": "Standard/Domestic household,
	// type "I", AS 3112, 3 pins".
	ConnectorTypeDomesticI ConnectorType = "DOMESTIC_I"
	// ConnectorTypeDomesticJ is "DOMESTIC_J": "Standard/Domestic household,
	// type "J", SEV 1011, 3 pins".
	ConnectorTypeDomesticJ ConnectorType = "DOMESTIC_J"
	// ConnectorTypeDomesticK is "DOMESTIC_K": "Standard/Domestic household,
	// type "K", DS 60884-2-D1, 3 pins".
	ConnectorTypeDomesticK ConnectorType = "DOMESTIC_K"
	// ConnectorTypeDomesticL is "DOMESTIC_L": "Standard/Domestic household,
	// type "L", CEI 23-16-VII, 3 pins".
	ConnectorTypeDomesticL ConnectorType = "DOMESTIC_L"
	// ConnectorTypeDomesticM is "DOMESTIC_M": "Standard/Domestic household,
	// type "M", BS 546, 3 pins".
	ConnectorTypeDomesticM ConnectorType = "DOMESTIC_M"
	// ConnectorTypeDomesticN is "DOMESTIC_N": "Standard/Domestic household,
	// type "N", NBR 14136, 3 pins".
	ConnectorTypeDomesticN ConnectorType = "DOMESTIC_N"
	// ConnectorTypeDomesticO is "DOMESTIC_O": "Standard/Domestic household,
	// type "O", TIS 166-2549, 3 pins".
	ConnectorTypeDomesticO ConnectorType = "DOMESTIC_O"
	// ConnectorTypeGBTAC is "GBT_AC": "Guobiao GB/T 20234.2 AC
	// socket/connector".
	ConnectorTypeGBTAC ConnectorType = "GBT_AC"
	// ConnectorTypeGBTDC is "GBT_DC": "Guobiao GB/T 20234.3 DC connector".
	ConnectorTypeGBTDC ConnectorType = "GBT_DC"
	// ConnectorTypeIEC603092Single16 is "IEC_60309_2_single_16": "IEC 60309-2
	// Industrial Connector single phase 16 amperes (usually blue)".
	ConnectorTypeIEC603092Single16 ConnectorType = "IEC_60309_2_single_16"
	// ConnectorTypeIEC603092Three16 is "IEC_60309_2_three_16": "IEC 60309-2
	// Industrial Connector three phases 16 amperes (usually red)".
	ConnectorTypeIEC603092Three16 ConnectorType = "IEC_60309_2_three_16"
	// ConnectorTypeIEC603092Three32 is "IEC_60309_2_three_32": "IEC 60309-2
	// Industrial Connector three phases 32 amperes (usually red)".
	ConnectorTypeIEC603092Three32 ConnectorType = "IEC_60309_2_three_32"
	// ConnectorTypeIEC603092Three64 is "IEC_60309_2_three_64": "IEC 60309-2
	// Industrial Connector three phases 64 amperes (usually red)".
	ConnectorTypeIEC603092Three64 ConnectorType = "IEC_60309_2_three_64"
	// ConnectorTypeIEC62196T1 is "IEC_62196_T1": "IEC 62196 Type 1 "SAE
	// J1772"".
	ConnectorTypeIEC62196T1 ConnectorType = "IEC_62196_T1"
	// ConnectorTypeIEC62196T1Combo is "IEC_62196_T1_COMBO": "Combo Type 1
	// based, DC".
	ConnectorTypeIEC62196T1Combo ConnectorType = "IEC_62196_T1_COMBO"
	// ConnectorTypeIEC62196T2 is "IEC_62196_T2": "IEC 62196 Type 2
	// "Mennekes"".
	ConnectorTypeIEC62196T2 ConnectorType = "IEC_62196_T2"
	// ConnectorTypeIEC62196T2Combo is "IEC_62196_T2_COMBO": "Combo Type 2
	// based, DC".
	ConnectorTypeIEC62196T2Combo ConnectorType = "IEC_62196_T2_COMBO"
	// ConnectorTypeIEC62196T3a is "IEC_62196_T3A": "IEC 62196 Type 3A".
	ConnectorTypeIEC62196T3a ConnectorType = "IEC_62196_T3A"
	// ConnectorTypeIEC62196T3c is "IEC_62196_T3C": "IEC 62196 Type 3C
	// "Scame"".
	ConnectorTypeIEC62196T3c ConnectorType = "IEC_62196_T3C"
	// ConnectorTypeMCS is "MCS": "The MegaWatt Charging System (MCS)
	// connector as developed by CharIN".
	ConnectorTypeMCS ConnectorType = "MCS"
	// ConnectorTypeNEMA520 is "NEMA_5_20": "NEMA 5-20, 3 pins".
	ConnectorTypeNEMA520 ConnectorType = "NEMA_5_20"
	// ConnectorTypeNEMA630 is "NEMA_6_30": "NEMA 6-30, 3 pins".
	ConnectorTypeNEMA630 ConnectorType = "NEMA_6_30"
	// ConnectorTypeNEMA650 is "NEMA_6_50": "NEMA 6-50, 3 pins".
	ConnectorTypeNEMA650 ConnectorType = "NEMA_6_50"
	// ConnectorTypeNEMA1030 is "NEMA_10_30": "NEMA 10-30, 3 pins".
	ConnectorTypeNEMA1030 ConnectorType = "NEMA_10_30"
	// ConnectorTypeNEMA1050 is "NEMA_10_50": "NEMA 10-50, 3 pins".
	ConnectorTypeNEMA1050 ConnectorType = "NEMA_10_50"
	// ConnectorTypeNEMA1430 is "NEMA_14_30": "NEMA 14-30, 3 pins, rating of
	// 30 A".
	ConnectorTypeNEMA1430 ConnectorType = "NEMA_14_30"
	// ConnectorTypeNEMA1450 is "NEMA_14_50": "NEMA 14-50, 3 pins, rating of
	// 50 A".
	ConnectorTypeNEMA1450 ConnectorType = "NEMA_14_50"
	// ConnectorTypePantographBottomUp is "PANTOGRAPH_BOTTOM_UP": "On-board
	// Bottom-up-Pantograph typically for bus charging".
	ConnectorTypePantographBottomUp ConnectorType = "PANTOGRAPH_BOTTOM_UP"
	// ConnectorTypePantographTopDown is "PANTOGRAPH_TOP_DOWN": "Off-board
	// Top-down-Pantograph typically for bus charging".
	ConnectorTypePantographTopDown ConnectorType = "PANTOGRAPH_TOP_DOWN"
	// ConnectorTypeSAEJ3400 is "SAE_J3400": "SAE J3400, also known as North
	// American Charging Standard (NACS), developed by Tesla, Inc in 2021."
	ConnectorTypeSAEJ3400 ConnectorType = "SAE_J3400"
	// ConnectorTypeTeslaR is "TESLA_R": "Tesla Connector "Roadster"-type
	// (round, 4 pin)".
	ConnectorTypeTeslaR ConnectorType = "TESLA_R"
	// ConnectorTypeTeslaS is "TESLA_S": "Tesla Connector "Model-S"-type
	// (oval, 5 pin). Mechanically compatible with SAE J3400 but uses CAN bus
	// for communication instead of power line communication."
	ConnectorTypeTeslaS ConnectorType = "TESLA_S"
)

// IsKnown reports whether the spec lists the value.
func (c ConnectorType) IsKnown() bool {
	switch c {
	case ConnectorTypeChademo, ConnectorTypeChaoji, ConnectorTypeDomesticA,
		ConnectorTypeDomesticB, ConnectorTypeDomesticC,
		ConnectorTypeDomesticD, ConnectorTypeDomesticE,
		ConnectorTypeDomesticF, ConnectorTypeDomesticG,
		ConnectorTypeDomesticH, ConnectorTypeDomesticI,
		ConnectorTypeDomesticJ, ConnectorTypeDomesticK,
		ConnectorTypeDomesticL, ConnectorTypeDomesticM,
		ConnectorTypeDomesticN, ConnectorTypeDomesticO, ConnectorTypeGBTAC,
		ConnectorTypeGBTDC, ConnectorTypeIEC603092Single16,
		ConnectorTypeIEC603092Three16, ConnectorTypeIEC603092Three32,
		ConnectorTypeIEC603092Three64, ConnectorTypeIEC62196T1,
		ConnectorTypeIEC62196T1Combo, ConnectorTypeIEC62196T2,
		ConnectorTypeIEC62196T2Combo, ConnectorTypeIEC62196T3a,
		ConnectorTypeIEC62196T3c, ConnectorTypeMCS, ConnectorTypeNEMA520,
		ConnectorTypeNEMA630, ConnectorTypeNEMA650, ConnectorTypeNEMA1030,
		ConnectorTypeNEMA1050, ConnectorTypeNEMA1430, ConnectorTypeNEMA1450,
		ConnectorTypePantographBottomUp, ConnectorTypePantographTopDown,
		ConnectorTypeSAEJ3400, ConnectorTypeTeslaR, ConnectorTypeTeslaS:
		return true
	default:
		return false
	}
}

// String returns the value as written in the spec.
func (c ConnectorType) String() string { return string(c) }

// ParseConnectorType returns the [ConnectorType] whose value is input. It
// accepts a value that the spec does not list.
//
// It returns a [*ValidationError] that wraps [ErrInvalidValue] if input is not
// valid UTF-8 or holds a control character.
func ParseConnectorType(input string) (ConnectorType, error) {
	return parseOpenEnum[ConnectorType](
		input, "ConnectorType", "Locations, ConnectorType",
	)
}
