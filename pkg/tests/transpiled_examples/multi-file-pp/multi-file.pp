lengthVar = 16

resource randomPassword "random:index/randomPassword:RandomPassword" {
	__logicalName = "randomPassword"
	length = lengthVar
	special = true
}

output password {
	__logicalName = "password"
	value = randomPassword.result
}
