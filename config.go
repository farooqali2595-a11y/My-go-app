package main

var Config = struct {
	OwnerNumber   string
	BotName       string
	OTPChannelIDs []string
	OTPApiURLs    []string
	Interval      int
}{
	OwnerNumber: "923011932595",
	BotName:     "Asad OTP Monitor",
	OTPChannelIDs: []string{
		"120363426378227264@newsletter",
	},
	OTPApiURLs: []string{
		"137.74.1.203/crapi/reseller/mdr.php?token=Qk5PSUNWfkJGUVZK",
	},
	Interval: 2, // ✅ 3 sec - faster than before
}
