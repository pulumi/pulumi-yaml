resource widget "objectref:referencingFirst:Widget" {
	__logicalName = "widget"
	settings = {
		name = "widget"
	}
}

resource gadget "objectref:referencingFirst:Gadget" {
	__logicalName = "gadget"
	widgetRef = {
		widget = widget
	}
}

resource alpha "objectref:referencedFirst:Alpha" {
	__logicalName = "alpha"
	settings = {
		name = "alpha"
	}
}

resource beta "objectref:referencedFirst:Beta" {
	__logicalName = "beta"
	alphaRef = {
		alpha = alpha
	}
}
