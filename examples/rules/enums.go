package rules

// Enum4 has 4 alternatives. Enum8, Enum16, and Enum64 show the larger sizes.
type Enum4 struct {
	Code string `json:"code" velo:"oneof=AED|AFN|ALL|AMD" validate:"oneof=AED AFN ALL AMD"`
}

type Enum8 struct {
	Code string `json:"code" velo:"oneof=AED|AFN|ALL|AMD|ANG|AOA|ARS|AUD" validate:"oneof=AED AFN ALL AMD ANG AOA ARS AUD"`
}

type Enum16 struct {
	Code string `json:"code" velo:"oneof=AED|AFN|ALL|AMD|ANG|AOA|ARS|AUD|AWG|AZN|BAM|BBD|BDT|BGN|BHD|BIF" validate:"oneof=AED AFN ALL AMD ANG AOA ARS AUD AWG AZN BAM BBD BDT BGN BHD BIF"`
}

type Enum64 struct {
	Code string `json:"code" velo:"oneof=AED|AFN|ALL|AMD|ANG|AOA|ARS|AUD|AWG|AZN|BAM|BBD|BDT|BGN|BHD|BIF|BMD|BND|BOB|BRL|BSD|BTN|BWP|BYN|BZD|CAD|CDF|CHF|CLP|CNY|COP|CRC|CUP|CVE|CZK|DJF|DKK|DOP|DZD|EGP|ERN|ETB|EUR|FJD|FKP|GBP|GEL|GHS|GIP|GMD|GNF|GTQ|GYD|HKD|HNL|HTG|HUF|IDR|ILS|INR|IQD|IRR|ISK|JMD" validate:"oneof=AED AFN ALL AMD ANG AOA ARS AUD AWG AZN BAM BBD BDT BGN BHD BIF BMD BND BOB BRL BSD BTN BWP BYN BZD CAD CDF CHF CLP CNY COP CRC CUP CVE CZK DJF DKK DOP DZD EGP ERN ETB EUR FJD FKP GBP GEL GHS GIP GMD GNF GTQ GYD HKD HNL HTG HUF IDR ILS INR IQD IRR ISK JMD"`
}

type NumberEnum64 struct {
	Code int `json:"code" velo:"oneof=0|7|14|21|28|35|42|49|56|63|70|77|84|91|98|105|112|119|126|133|140|147|154|161|168|175|182|189|196|203|210|217|224|231|238|245|252|259|266|273|280|287|294|301|308|315|322|329|336|343|350|357|364|371|378|385|392|399|406|413|420|427|434|441" validate:"oneof=0 7 14 21 28 35 42 49 56 63 70 77 84 91 98 105 112 119 126 133 140 147 154 161 168 175 182 189 196 203 210 217 224 231 238 245 252 259 266 273 280 287 294 301 308 315 322 329 336 343 350 357 364 371 378 385 392 399 406 413 420 427 434 441"`
}

// EnumForms holds the forms of an enum that uses a switch.
type EnumForms struct {
	Repeated string `json:"repeated" velo:"oneof=a|a|b|c|d|e|f|g|h"`
	Excluded string `json:"excluded" velo:"noneof=a|b|c|d|e|f|g|h"`
	Spaced   string `json:"spaced" velo:"oneof=a b|c|d|e|f|g|h|i"`
	Small    *int8  `json:"small" velo:"omitempty,oneof=-128|-1|0|1|2|3|4|127"`
	Level    Level  `json:"level" velo:"oneof=1|2|3|4|5|6|7|255"`
}
