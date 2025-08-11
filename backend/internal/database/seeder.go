package database

import (
	"log"
	"anketapp/internal/models"
)

func SeedAttributes() error {
	// Check if attributes already exist
	var count int64
	DB.Model(&models.AttributeCategory{}).Count(&count)
	if count > 0 {
		log.Println("Attributes already exist, skipping seed...")
		return nil
	}

	// Profession category
	professionCategory := models.AttributeCategory{
		Name: "Meslek",
		Type: "profession",
		Attributes: []models.Attribute{
			{Name: "Yazılım Geliştirici", Icon: "💻", Color: "#3498db"},
			{Name: "Tasarımcı", Icon: "🎨", Color: "#e74c3c"},
			{Name: "Öğretmen", Icon: "📚", Color: "#f39c12"},
			{Name: "Doktor", Icon: "⚕️", Color: "#27ae60"},
			{Name: "Mühendis", Icon: "⚙️", Color: "#34495e"},
			{Name: "Avukat", Icon: "⚖️", Color: "#8e44ad"},
			{Name: "Hemşire", Icon: "💉", Color: "#e91e63"},
			{Name: "Pazarlama Uzmanı", Icon: "📊", Color: "#00bcd4"},
			{Name: "Muhasebeci", Icon: "📈", Color: "#795548"},
			{Name: "Girişimci", Icon: "🚀", Color: "#ff5722"},
		},
	}

	// Age category
	ageCategory := models.AttributeCategory{
		Name: "Yaş Aralığı",
		Type: "age",
		Attributes: []models.Attribute{
			{Name: "10-18", Icon: "👶", Color: "#3498db"},
			{Name: "19-25", Icon: "🧑", Color: "#e74c3c"},
			{Name: "26-35", Icon: "👨", Color: "#f39c12"},
			{Name: "36-45", Icon: "🧔", Color: "#27ae60"},
			{Name: "46-60", Icon: "👴", Color: "#8e44ad"},
			{Name: "60+", Icon: "👵", Color: "#795548"},
		},
	}

	// Hobby category
	hobbyCategory := models.AttributeCategory{
		Name: "Hobiler",
		Type: "hobby",
		Attributes: []models.Attribute{
			{Name: "Spor", Icon: "⚽", Color: "#4caf50"},
			{Name: "Müzik", Icon: "🎵", Color: "#2196f3"},
			{Name: "Okuma", Icon: "📚", Color: "#ff9800"},
			{Name: "Seyahat", Icon: "✈️", Color: "#9c27b0"},
			{Name: "Yürüyüş", Icon: "🚶", Color: "#607d8b"},
			{Name: "Yemek", Icon: "🍳", Color: "#e91e63"},
			{Name: "Oyun", Icon: "🎮", Color: "#3f51b5"},
			{Name: "Sinema", Icon: "🎥", Color: "#009688"},
		},
	}

	// Interest category
	interestCategory := models.AttributeCategory{
		Name: "İlgi Alanları",
		Type: "interest",
		Attributes: []models.Attribute{
			{Name: "Teknoloji", Icon: "💻", Color: "#3498db"},
			{Name: "Bilim", Icon: "🔬", Color: "#e74c3c"},
			{Name: "Sanat", Icon: "🎨", Color: "#f39c12"},
			{Name: "Ekonomi", Icon: "💰", Color: "#27ae60"},
			{Name: "Siyaset", Icon: "🏦", Color: "#34495e"},
			{Name: "Tarih", Icon: "🏛️", Color: "#8e44ad"},
			{Name: "Psikoloji", Icon: "🧠", Color: "#16a085"},
			{Name: "Felsefe", Icon: "🤔", Color: "#d35400"},
		},
	}

	// Eğitim Durumu category
	educationCategory := models.AttributeCategory{
		Name: "Eğitim Durumu",
		Type: "education",
		Attributes: []models.Attribute{
			{Name: "Lise", Icon: "🏫", Color: "#3498db"},
			{Name: "Ön Lisans", Icon: "📑", Color: "#e74c3c"},
			{Name: "Lisans", Icon: "🎓", Color: "#f39c12"},
			{Name: "Yüksek Lisans", Icon: "👨‍🎓", Color: "#27ae60"},
			{Name: "Doktora", Icon: "🤓", Color: "#8e44ad"},
			{Name: "Öğrenci", Icon: "📚", Color: "#00bcd4"},
		},
	}

	// İlişki Durumu category
	relationshipCategory := models.AttributeCategory{
		Name: "İlişki Durumu",
		Type: "relationship",
		Attributes: []models.Attribute{
			{Name: "Bekar", Icon: "😎", Color: "#3498db"},
			{Name: "Evli", Icon: "💑", Color: "#e74c3c"},
			{Name: "Nişanlı", Icon: "💍", Color: "#f39c12"},
			{Name: "Flörtüm Var", Icon: "❤️", Color: "#e91e63"},
			{Name: "Açık İlişki", Icon: "🎈", Color: "#9c27b0"},
			{Name: "Karmaşık", Icon: "😕", Color: "#607d8b"},
		},
	}

	// Kisilik Tipi category
	personalityCategory := models.AttributeCategory{
		Name: "Kişilik Tipi",
		Type: "personality",
		Attributes: []models.Attribute{
			{Name: "Dışa Dönük", Icon: "🎉", Color: "#ff5722"},
			{Name: "İçe Dönük", Icon: "🤔", Color: "#795548"},
			{Name: "Sakin", Icon: "🧘", Color: "#4caf50"},
			{Name: "Enerjik", Icon: "⚡", Color: "#ffc107"},
			{Name: "Yaratıcı", Icon: "🎨", Color: "#e91e63"},
			{Name: "Analitik", Icon: "📊", Color: "#3f51b5"},
			{Name: "Lider", Icon: "👑", Color: "#ff9800"},
			{Name: "Yardımsever", Icon: "🤝", Color: "#00bcd4"},
		},
	}

	// Ülke category
	countryCategory := models.AttributeCategory{
		Name: "Ülke",
		Type: "country",
		Attributes: []models.Attribute{
			{Name: "Türkiye", Icon: "🇹🇷", Color: "#e74c3c"},
			{Name: "ABD", Icon: "🇺🇸", Color: "#3498db"},
			{Name: "Almanya", Icon: "🇩🇪", Color: "#f39c12"},
			{Name: "İngiltere", Icon: "🇬🇧", Color: "#2c3e50"},
			{Name: "Fransa", Icon: "🇫🇷", Color: "#3498db"},
			{Name: "İtalya", Icon: "🇮🇹", Color: "#27ae60"},
			{Name: "İspanya", Icon: "🇪🇸", Color: "#e74c3c"},
			{Name: "Kanada", Icon: "🇨🇦", Color: "#e74c3c"},
			{Name: "Japonya", Icon: "🇯🇵", Color: "#ecf0f1"},
			{Name: "Avustralya", Icon: "🇦🇺", Color: "#3498db"},
		},
	}


	// Create categories with attributes
	if err := DB.Create(&professionCategory).Error; err != nil {
		return err
	}

	if err := DB.Create(&ageCategory).Error; err != nil {
		return err
	}

	if err := DB.Create(&hobbyCategory).Error; err != nil {
		return err
	}

	if err := DB.Create(&interestCategory).Error; err != nil {
		return err
	}

	if err := DB.Create(&educationCategory).Error; err != nil {
		return err
	}

	if err := DB.Create(&relationshipCategory).Error; err != nil {
		return err
	}

	if err := DB.Create(&personalityCategory).Error; err != nil {
		return err
	}

	if err := DB.Create(&countryCategory).Error; err != nil {
		return err
	}

	log.Println("Attributes seeded successfully")
	return nil
}