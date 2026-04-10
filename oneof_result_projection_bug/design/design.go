package design

import . "goa.design/goa/v3/dsl"

var _ = API("oneof-result-projection-bug", func() {
	Title("OneOf Result Projection Bug")
	Description("Minimal reproduction for Goa HTTP client code generation around ResultType views and OneOf.")
})

var _ = Service("zoo", func() {
	HTTP(func() {
		Path("/zoo")
	})

	Method("list_animals", func() {
		Result(CollectionOf(Animal), func() {
			View("default")
		})
		HTTP(func() {
			GET("/animals")
			Response(StatusOK)
		})
	})

	Method("create_animal", func() {
		Payload(func() {
			Attribute("name", String)
			AnimalDetailsOneOf()
			Required("name")
		})
		Result(CreateAnimalResult)
		HTTP(func() {
			POST("/animals")
			Response(StatusCreated)
		})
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

var Animal = ResultType("application/vnd.oneof-result-projection-bug.animal", func() {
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

var CreateAnimalResult = Type("CreateAnimalResult", func() {
	Attribute("id", String)
	Required("id")
})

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
