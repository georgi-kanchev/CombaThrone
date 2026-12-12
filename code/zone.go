package game

import (
	"game/code/constants/base"
	char "game/code/constants/character"
	"game/code/constants/clouds"
	"game/code/constants/music"
	"game/code/constants/team"
	"game/code/constants/zone"
	"pure-game-kit/packages/assets"
	"pure-game-kit/packages/geometry"
	"pure-game-kit/packages/graphics"
	"pure-game-kit/packages/utility/collection"
	"pure-game-kit/packages/utility/color"
	"pure-game-kit/packages/utility/color/palette"
	"pure-game-kit/packages/utility/number"
	"pure-game-kit/packages/utility/random"
	"pure-game-kit/packages/utility/text"
)

type Zone struct {
	Name, Info string
	Kind       zone.Enum
	Music      music.Enum

	Ground, Clouds, Buildings *graphics.Object

	WindSpeed float32
	SkyColor  uint

	FlagFrames []assets.ImageId

	CharsInBattle    [6]char.Enum
	CharsAfterBattle [3]char.Enum
}

var Clouds [clouds.COUNT][]assets.ImageId
var ZoneBackgrounds [zone.COUNT]assets.ImageId
var Zones [zone.COUNT]*Zone

func NewZone(kind zone.Enum) *Zone {
	var names = [zone.COUNT]string{"Field", "Ruins", "Forest", "Swamp", "Desert", "Docks", "Ocean", "Glacier", "Cave", "Mine", "Hell"}
	var skyColors = [zone.COUNT]uint{
		zone.Field: color.TagRGBA("rgb(98, 171, 212)"), zone.Ruins: color.TagRGBA("rgb(98, 171, 212)"),
		zone.Forest: color.TagRGBA("rgb(31, 55, 54)"), zone.Swamp: color.TagRGBA("rgb(92, 107, 83)"),
		zone.Desert: color.TagRGBA("rgb(155, 240, 253)"), zone.Docks: color.TagRGBA("rgb(98, 171, 212)"),
		zone.Ocean: color.TagRGBA("rgb(98, 171, 212)"), zone.Glacier: color.TagRGBA("rgb(155, 240, 253)"),
		zone.Cave: color.TagRGBA("rgb(72, 54, 59)"), zone.Mine: color.TagRGBA("rgb(61, 36, 59)"),
		zone.Hell: color.TagRGBA("rgb(227, 177, 109)")}
	var infos = [zone.COUNT]string{"The Field of the Vanilla-gers", "The Ruins of the Robbing Hoods",
		"The Forest of the Cast-aways & Potion-eers", "The Swamp of the Abomi Nation",
		"The Desert of the Sarcopha-guys", "The Docks of the Plank-ton Squid-iots",
		"The Cliff of the Balloon-a-ticks", "The Glacier of the Satan Claws & Co.",
		"The Cave of the Troglo-bites", "The Mine of the ???????-????", /*Masquer-oids*/
		"The Hell of the Demons-trosities"}
	var cloudPerZone = [zone.COUNT]clouds.Enum{zone.Field: clouds.Normal, zone.Ruins: clouds.Normal, zone.Forest: clouds.NONE,
		zone.Swamp: clouds.NONE, zone.Desert: clouds.NONE, zone.Docks: clouds.Windy, zone.Ocean: clouds.Windy,
		zone.Glacier: clouds.Windy, zone.Cave: clouds.NONE, zone.Mine: clouds.NONE, zone.Hell: clouds.NONE}
	var ground = graphics.NewTilemap(Layers[zone.LayerOffset+int(kind)*2])
	var buildings = graphics.NewTilemap(Layers[zone.LayerOffset+int(kind)*2+1])
	var randomClouds = Clouds[cloudPerZone[kind]]
	var cloud = random.Pick(randomClouds...)
	var windSpeed, cloudsSprite = float32(0), graphics.NewSprite(0, 0, 1, cloud)
	var battleMusic, flagGroup = music.StoryMap, "flag-" + text.ToLowerCase(names[kind])
	var charsAfterBattle = [zone.COUNT][3]char.Enum{
		zone.Field: [3]char.Enum{char.Horse, char.Hare, char.Bunny},
		zone.Ruins: [3]char.Enum{char.Vulture, char.Raven, char.Snake}}
	var charsInBattle = [zone.COUNT][6]char.Enum{
		zone.Field: [6]char.Enum{char.Miner, char.Cook, char.Bowyer, char.Smith, char.Kid, char.Fisherman},
		zone.Ruins: [6]char.Enum{char.Troll, char.Spearlin, char.Stabber, char.Arbalestier, char.Gunner}}

	switch cloudPerZone[kind] {
	case clouds.NONE:
		windSpeed = random.Range[float32](0.2, 0.7)
	case clouds.Normal:
		collection.Remove(randomClouds, cloud) // field and ruins shouldn't have the same clouds
		windSpeed = random.Range[float32](0.5, 2.0)
	}
	if cloudPerZone[kind] == clouds.Windy || kind == zone.Desert {
		windSpeed = random.Range[float32](2.0, 5.0)
	} else if kind == zone.Hell {
		windSpeed = 1
	}
	cloudsSprite.ImageCrop = cloud.CropArea()

	if number.IsBetween(kind, zone.Ruins, zone.Glacier, true, true) {
		battleMusic = music.SceneBattle1
	} else if number.IsBetween(kind, zone.Cave, zone.Hell, true, true) {
		battleMusic = music.SceneBattle2
	}

	return &Zone{Ground: &ground, Buildings: &buildings, SkyColor: skyColors[kind], Kind: kind, Clouds: &cloudsSprite,
		WindSpeed: windSpeed, FlagFrames: Decor.Crops(flagGroup), Name: names[kind], Info: infos[kind], Music: battleMusic,
		CharsInBattle: charsInBattle[kind], CharsAfterBattle: charsAfterBattle[kind]}
}

//=================================================================

func (z *Zone) UpdateBack() {
	View.DrawColor(z.SkyColor)

	z.Clouds.ImageCrop.X -= z.WindSpeed * DeltaTimeScaled()
	View.DrawObject(z.Clouds)

	View.DrawImage(0, 0, z.Ground.Width, z.Ground.Height, 0, ZoneBackgrounds[z.Kind], palette.White, geometry.Area{})

	var buildingWind = z.WindSpeed
	z.Buildings.Details.TileTimeScale = TimeScale * buildingWind
	View.DrawObject(z.Buildings)
}
func (z *Zone) UpdateFront() {
	if Bases[team.Ally].Kind < base.Barrack {
		z.Ground.X = -TileSize * 4
		View.DrawObject(z.Ground)
	}
	if Bases[team.Enemy].Kind < base.Barrack {
		z.Ground.X = TileSize * 4
		View.DrawObject(z.Ground)
	}
	z.Ground.X = 0
	View.DrawObject(z.Ground)
}
