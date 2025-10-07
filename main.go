package main

import (
	"bytes"
	"fmt"
	"image"
	_ "image/png"
	"io"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/audio/mp3"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/colornames"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
)

type gameState int

const (
	gameStateStart gameState = iota
	gameStatePlay
	gameStateGameOver
)

type Laser struct {
	x, y  float64
	speed float64
}
type Meteor struct {
	x, y   float64
	speed  float64
	image  *ebiten.Image
	active bool
}
type Explosion struct {
	x, y     float64
	frame    int
	maxFrame int
}

type scrollDemo struct {
	player          *ebiten.Image
	yloc            int
	xloc            int
	speed           int
	background      *ebiten.Image
	backgroundXView int
	state           gameState
	font            font.Face
	lasers          []Laser
	meteors         []Meteor
	meteorImage     *ebiten.Image
	explosions      []Explosion
	audioContext    *audio.Context
	shootingSound   *audio.Player
	explosionSound  *audio.Player
	score           int
}

func (demo *scrollDemo) Update() error {
	switch demo.state {
	case gameStateStart:
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			demo.state = gameStatePlay
		}
		return nil

	case gameStatePlay:
		backgroundWidth := demo.background.Bounds().Dx()
		maxX := backgroundWidth * 2
		demo.backgroundXView -= 4
		demo.backgroundXView %= maxX

		// Move spaceship up/down
		if ebiten.IsKeyPressed(ebiten.KeyUp) {
			demo.yloc -= demo.speed
		}
		if ebiten.IsKeyPressed(ebiten.KeyDown) {
			demo.yloc += demo.speed
		}
		if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
			laser := Laser{
				x:     float64(demo.xloc) + 80,
				y:     float64(demo.yloc) + 20,
				speed: 10,
			}
			demo.lasers = append(demo.lasers, laser)
			demo.soundPlayer(demo.shootingSound)
		}
		activeLasers := demo.lasers[:0]
		for _, l := range demo.lasers {
			l.x += l.speed
			if l.x < 2000 {
				activeLasers = append(activeLasers, l)
			}
		}
		demo.lasers = activeLasers

		if rand.Intn(60) == 0 {
			demo.generateMeteor()
		}
		activeMeteors := demo.meteors[:0]
		for _, m := range demo.meteors {
			m.x -= m.speed
			if m.x > -100 && m.active {
				activeMeteors = append(activeMeteors, m)
			}
		}
		demo.meteors = activeMeteors
		for lc := 0; lc < len(demo.lasers); lc++ {
			l := demo.lasers[lc]
			lRect := imageRect(l.x, l.y, 20, 4)

			for mc := 0; mc < len(demo.meteors); mc++ {
				m := demo.meteors[mc]
				mRect := imageRect(m.x, m.y, float64(m.image.Bounds().Dx()), float64(m.image.Bounds().Dy()))

				if checkCollision(lRect, mRect) {
					demo.meteors[mc].active = false
					demo.lasers[lc].x = 99999
					demo.soundPlayer(demo.explosionSound)
					demo.score++

				}

			}

		}

		filtered := demo.meteors[:0]
		for _, m := range demo.meteors {
			if m.active {
				filtered = append(filtered, m)
			}
		}

		demo.meteors = filtered
		for _, m := range demo.meteors {
			if m.x < float64(demo.xloc+60) && m.x > float64(demo.xloc) && m.y < float64(demo.yloc+60) && m.y > float64(demo.yloc) {
				demo.state = gameStateGameOver
				break
			}
		}

	}

	return nil
}
func (demo *scrollDemo) resetGame() {
	demo.xloc = 200
	demo.yloc = 400
	demo.lasers = nil
	demo.meteors = nil
	demo.explosions = nil
	demo.score = 0

}
func imageRect(x, y, w, h float64) image.Rectangle {
	return image.Rect(int(x), int(y), int(x+w), int(y+h))
}

func checkCollision(a, b image.Rectangle) bool {
	return a.Overlaps(b)

}
func (demo *scrollDemo) soundPlayer(p *audio.Player) {
	if p == nil {
		return
	}
	p.Rewind()
	p.Play()
}
func (demo *scrollDemo) Draw(screen *ebiten.Image) {
	if demo.state == gameStateStart {
		drawFace := text.NewGoXFace(demo.font)
		textOpts := &text.DrawOptions{}
		textOpts.GeoM.Reset()
		w, h := screen.Size()
		textOpts.GeoM.Translate(float64(w)/2-200, float64(h)/2)
		textOpts.ColorScale.ScaleWithColor(colornames.Red)
		text.Draw(screen, "Spaceship Game! Press Space to Start!", drawFace, textOpts)

	} else {
		drawOps := ebiten.DrawImageOptions{}
		const repeat = 3
		backgroundWidth := demo.background.Bounds().Dx()

		for count := 0; count < repeat; count++ {
			drawOps.GeoM.Reset()
			drawOps.GeoM.Translate(float64(backgroundWidth*count), 0)
			drawOps.GeoM.Translate(float64(demo.backgroundXView), 0)
			screen.DrawImage(demo.background, &drawOps)
		}
		playerOps := &ebiten.DrawImageOptions{}
		playerOps.GeoM.Scale(0.2, 0.2) // shrink the ship to 30% of its original size
		playerOps.GeoM.Translate(float64(demo.xloc), float64(demo.yloc))
		screen.DrawImage(demo.player, playerOps)

		for _, l := range demo.lasers {
			laserBeam := ebiten.NewImage(20, 4)
			laserBeam.Fill(colornames.Red)
			laserOps := &ebiten.DrawImageOptions{}
			laserOps.GeoM.Translate(l.x, l.y)
			screen.DrawImage(laserBeam, laserOps)
		}
		for _, m := range demo.meteors {
			if m.active {
				mOps := &ebiten.DrawImageOptions{}
				mOps.GeoM.Scale(0.4, 0.4)
				mOps.GeoM.Translate(m.x, m.y)
				screen.DrawImage(m.image, mOps)
			}

		}

	}
	if demo.state == gameStateGameOver {
		drawFace := text.NewGoXFace(demo.font)
		textOpts := &text.DrawOptions{}
		textOpts.GeoM.Translate(400, 500)
		textOpts.ColorScale.ScaleWithColor(colornames.Red)
		text.Draw(screen, "Game Over", drawFace, textOpts)
	}
	ebitenutil.DebugPrint(screen, fmt.Sprintf("Score: %d", demo.score))

}
func (s scrollDemo) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return outsideWidth, outsideHeight
}

func main() {
	rand.Seed(time.Now().UnixNano())
	ebiten.SetFullscreen(true)
	const sampleRate = 44100
	audioContext := audio.NewContext(sampleRate)
	shootFile, err := os.ReadFile("shoot.mp3")
	if err != nil {
		log.Fatal("Unable to load shoot.mp3: ", err)
	}
	shootStream, err := mp3.DecodeWithSampleRate(sampleRate, bytes.NewReader(shootFile))
	if err != nil {
		log.Fatal(err)
	}
	shootSound, err := audio.NewPlayer(audioContext, shootStream)
	if err != nil {
		log.Fatal(err)
	}
	explodeFile, err := os.ReadFile("explode.mp3")
	if err != nil {
		log.Fatal("Unable to load explode.mp3: ", err)
	}
	explodeStream, err := mp3.DecodeWithSampleRate(sampleRate, bytes.NewReader(explodeFile))
	if err != nil {
		log.Fatal(err)
	}
	explodeSound, err := audio.NewPlayer(audioContext, explodeStream)
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowTitle("Scroller Example")
	//New image from file returns image as image.Image (_) and ebiten.Image
	backgroundPict, _, err := ebitenutil.NewImageFromFile("space.jpeg")
	if err != nil {
		fmt.Println("Unable to load background image:", err)
		return
	}
	shipImage, _, err := ebitenutil.NewImageFromFile("spaceship.png")
	if err != nil {
		fmt.Println("Unable to load background image:", err)
		return
	}
	meteorImage, _, err := ebitenutil.NewImageFromFile("meteor.png")
	if err != nil {
		fmt.Println("Unable to load background image:", err)
	}

	demo := scrollDemo{
		player:         shipImage,
		xloc:           200,
		speed:          3,
		yloc:           400,
		background:     backgroundPict,
		font:           LoadFont("Square-Black.ttf", 24),
		meteorImage:    meteorImage,
		audioContext:   audioContext,
		shootingSound:  shootSound,
		explosionSound: explodeSound,
	}
	err = ebiten.RunGame(&demo)
	if err != nil {
		fmt.Println("Failed to run game", err)
	}
}

func LoadFont(fontFile string, size float64) font.Face {
	fileHandle, err := os.Open(fontFile)
	if err != nil {
		log.Fatal(err)
	}
	defer fileHandle.Close()

	fontData, err := io.ReadAll(fileHandle)
	if err != nil {
		log.Fatal(err)
	}
	ttFont, err := opentype.Parse(fontData)
	if err != nil {
		log.Fatal(err)
	}
	fontFace, err := opentype.NewFace(ttFont, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		log.Fatal(err)
	}
	return fontFace
}
func (demo *scrollDemo) generateMeteor() {
	screenWidth, screenHeight := ebiten.WindowSize()
	mh := 64
	if demo.meteorImage != nil {
		mh = demo.meteorImage.Bounds().Dx()
	}
	maxY := screenHeight - mh - 15
	if maxY < 15 {
		maxY = 15
	}
	m := &Meteor{
		x:      float64(screenWidth) + float64(rand.Intn(1500)),
		y:      float64(rand.Intn(maxY)),
		speed:  float64(3 + rand.Intn(3)),
		image:  demo.meteorImage,
		active: true,
	}
	demo.meteors = append(demo.meteors, *m)
}
