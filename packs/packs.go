// Package packs holds the rule packs that ship inside Harmattan. Packs are data, never code.
package packs

import _ "embed"

// Schema describes the packs that programmes and states write.
//
//go:embed pack.schema.json
var Schema []byte

//go:embed ng/rules.json
var NGRules []byte

// Immunisation is the first programme on top of the national rules.
//
//go:embed ng-immunisation/rules.json
var Immunisation []byte

// Medicines covers prescriptions and medicine handed over.
//
//go:embed ng-medicines/rules.json
var Medicines []byte

// Insurance covers a patient's cover and the claims made on it.
//
//go:embed ng-insurance/rules.json
var Insurance []byte

// Codes covers the code lists used for diagnoses and laboratory results.
//
//go:embed ng-codes/rules.json
var Codes []byte

//go:embed ng/reference.json
var NGReference []byte

// NGWards is every ward name GRID3 lists, by local government area. It has its own licence: see NOTICE.
//
//go:embed ng/wards.json.gz
var NGWards []byte

// NGGuide is Nigeria's draft immunisation guide, definitions only, with contact details removed.
//
//go:embed ng/guide.json.gz
var NGGuide []byte

// NGCore is Nigeria Core, the national draft guide. ng/core.py makes it from the published package.
//
//go:embed ng/core.json.gz
var NGCore []byte

// Guides holds each guide's definitions under the name and version that the packs give it.
var Guides = map[string][]byte{
	"ng.gov.digitalhealth.fhir-ig 0.1.0": NGCore,
	"ng.gov.nphcda.immunization 0.9.0":   NGGuide,
}

// Requirements lists what Nigeria asks of health software, and which checks answer it.
//
//go:embed ng/requirements.json
var Requirements []byte

//go:embed fhir/rules.json
var FHIRRules []byte
