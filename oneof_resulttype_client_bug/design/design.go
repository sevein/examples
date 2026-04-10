package design

import . "goa.design/goa/v3/dsl"

var _ = API("oneof-resulttype-client-bug", func() {
	Title("OneOf ResultType Client Bug")
	Description("Minimal reproduction for Goa HTTP client code generation around OneOf and ResultType.")
})

var _ = Service("zoo", func() {
	HTTP(func() {
		Path("/zoo")
	})

	Method("create_animal", func() {
		Payload(Animal)
		Result(CollectionOf(StoredAnimal))
		HTTP(func() {
			POST("/animals")
			Response(StatusOK)
		})
	})
})

var Animal = Type("Animal", func() {
	Attribute("name", String)
	AnimalDetailsOneOf()
	Required("name")
})

var StoredAnimal = ResultType("application/vnd.oneof-resulttype-client-bug.animal", func() {
	Reference(Animal)
	TypeName("StoredAnimal")

	Attributes(func() {
		Attribute("name")
		Attribute("details")
	})

	View("default", func() {
		Attribute("name")
		Attribute("details")
	})

	Required("name")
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
