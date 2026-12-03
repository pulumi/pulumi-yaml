resource objectList "array-or-any:index:ObjectList" {
	__logicalName = "objectList"
	values = [
		{
			"itemName" = "first"
		},
		{
			"itemName" = "second"
		}
	]
}

resource objectAny "array-or-any:index:ObjectList" {
	__logicalName = "objectAny"
	values = {
		"any" = true
	}
}
