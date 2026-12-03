resource stringList "array-or-any:index:StringList" {
	__logicalName = "stringList"
	values = [
		"a",
		"b",
		"c"
	]
}

resource stringAny "array-or-any:index:StringList" {
	__logicalName = "stringAny"
	values = {
		"any" = true
	}
}
