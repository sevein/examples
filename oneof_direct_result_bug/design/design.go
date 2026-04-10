package design

import . "goa.design/goa/v3/dsl"

var _ = API("oneof-direct-result-bug", func() {
	Title("OneOf Direct Result Bug")
	Description("Minimal reproduction for Goa code generation around direct ResultType responses that contain OneOf.")
})

var _ = Service("zoo", func() {
	HTTP(func() {
		Path("/zoo")
	})

	Method("show_animal", func() {
		Payload(func() {
			Attribute("id", String)
			Required("id")
		})
		Result(Animal)
		HTTP(func() {
			GET("/animals/{id}")
			Response(StatusOK)
		})
	})
})

var Animal = ResultType("application/vnd.oneof-direct-result-bug.animal", func() {
	TypeName("Animal")
	Attributes(func() {
		Attribute("name", String)
		AnimalDetailsOneOf()
		Attribute("id", String)
	})
	View("default", func() {
		Attribute("name")
		Attribute("id")
	})
	Required("name", "id")
})

func AnimalDetailsOneOf() {
	OneOf("details", func() {
		Attribute("cat", CatDetails)
		Attribute("dog", DogDetails)
		Attribute("bird", BirdDetails)
		Attribute("fish", FishDetails)
	})
}

var CatDetails = Type("CatDetails", func() {
	Attribute("favorite_spot", String)
	Attribute("lives_left", Int)
	Required("favorite_spot", "lives_left")
})

var DogDetails = Type("DogDetails", func() {
	Attribute("favorite_park", String)
	Attribute("plays_fetch", Boolean)
	Required("favorite_park", "plays_fetch")
})

var BirdDetails = Type("BirdDetails", func() {
	Attribute("can_fly", Boolean)
	Attribute("vocabulary_size", Int)
	Required("can_fly", "vocabulary_size")
})

var FishDetails = Type("FishDetails", func() {
	Attribute("water_type", String)
	Required("water_type")
})
