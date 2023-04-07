package delivery

// import (
// 	"fmt"
// 	"time"

// 	"github.com/indirapravianti/config"
// 	"github.com/indirapravianti/model"
// 	"github.com/indirapravianti/repository"
// 	"github.com/indirapravianti/usecase"
// 	"gorm.io/gorm"
// )

// /////////////////////////SOAL NOMOR 1
// func Farmer() {
// 	db := CreateConnect()
// 	farmerRepository := repository.NewFarmerRepository(db)
// 	farmerUseCase := usecase.NewFarmerUseCase(farmerRepository)

// 	//////////////////////////CREATE A FARMER
// 	farmer := model.Farmer{
// 		Name:        "Maria",
// 		Address:     "Manhattan",
// 		PhoneNumber: "390335578765",
// 	}
// 	err := farmerUseCase.Create(farmer)
// 	if err != nil {
// 		panic(err)
// 	}

// 	// ////////////////////////////GET A FARMER
// 	// farmerId := "5ede1046-ed65-41ea-8846-e9c52b679e54"
// 	// singleFarmer, err := farmerUseCase.FindById(farmerId)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }

// 	// /////////////////////////////GET ALL FARMERS
// 	// listOfFarmers, err := farmerUseCase.FindAll()
// 	// if err != nil {
// 	// 	panic(err)
// 	// } else {
// 	// 	for _, v := range listOfFarmers {
// 	// 		fmt.Println(v)
// 	// 	}
// 	// }

// 	// /////////////////////////////////UPDATE A FARMER
// 	// var farmer model.Farmer
// 	// farmer.ID = "fe45be5d-8422-4963-b46a-abf36005a543"
// 	// farmer.Address = "Singapore"
// 	// err := farmerUseCase.SaveData(farmer)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }

// 	// /////////////////////////////////DELETE A FARMER
// 	// farmerId :="b9b7d7fb-a30f-4c39-a400-e75f5482caeb"
// 	// err := farmerUseCase.DeleteData(farmerId)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }

// }
// /////////////////////////SOAL NOMOR 2
// func Plant() {
// 	db := CreateConnect()

// 	plantRepository := repository.NewPlantRepository(db)
// 	plantUseCase := usecase.NewPlantUseCase(plantRepository)
// 	// //////////////////////////CREATE A PLANT
// 	plant := model.Plant{
// 		BaseModel: model.BaseModel{
// 			UpdatedBy: "Indira",
// 			CreatedBy: "Indira",
// 		},
// 		Name: "Pohon Mangga",
// 	}
// 	err := plantUseCase.Create(plant)
// 	if err != nil {
// 		panic(err)
// 	}

// 	// //////////////////////////////GET A PLANT
// 	// plantId := "699ea3f3-3a48-4d15-8554-0094e098645e"
// 	// singlePlant, err := plantUseCase.FindById(plantId)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }
// 	// fmt.Println("Id: ", singlePlant.ID)
// 	// fmt.Println("Name: ", singlePlant.Name)
// 	// fmt.Println("Created by: ", singlePlant.CreatedBy)

// 	//////////////////////////////////GET ALL PLANTS
// 	// listOfPlants, err := plantUseCase.FindAll()
// 	// if err != nil {
// 	// 	panic(err)
// 	// } else {
// 	// 	for _, v := range listOfPlants {
// 	// 		fmt.Println(v)
// 	// 	}
// 	// }

// 	// /////////////////////////////////UPDATE A PLANT
// 	// var plant model.Plant
// 	// plant.ID = "699ea3f3-3a48-4d15-8554-0094e098645e"
// 	// plant.CreatedBy= "Bambang"
// 	// err := plantUseCase.SaveData(&plant)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }

// 	// /////////////////////////////////DELETE A PLANT
// 	// plantId :="699ea3f3-3a48-4d15-8554-0094e098645e"
// 	// err := plantUseCase.DeleteData(plantId)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }

// }
// /////////////////////////SOAL NOMOR 3
// func Fertilizer() {
// 	db := CreateConnect()

// 	fertilizerRepository := repository.NewFertilizerRepository(db)
// 	fertilizerUseCase := usecase.NewFertilizerUseCase(fertilizerRepository)
// 	// CREATE A FERTILIZER
// 	fertilizer := model.Fertilizer{
// 		Name:  "Pupuk C",
// 		Stock: 10,
// 	}
// 	err := fertilizerUseCase.Create(fertilizer)
// 	if err != nil {
// 		panic(err)
// 	}

// 	// //////////////////////////////GET A FERTILIZER
// 	ferId := "5886e3e7-93ac-4314-8ad7-91a68e0cc914"
// 	singleFertilizer, err := fertilizerUseCase.FindById(ferId)
// 	if err != nil {
// 		panic(err)
// 	}
// 	fmt.Println("Id: ", singleFertilizer.ID)
// 	fmt.Println("Name: ", singleFertilizer.Name)

// 	//////////////////////////////////GET ALL FERTILIZERS
// 	// listOfFer, err := fertilizerUseCase.FindAll()
// 	// if err != nil {
// 	// 	panic(err)
// 	// } else {
// 	// 	for _, v := range listOfFer {
// 	// 		fmt.Println(v)
// 	// 	}
// 	// }

// 	// /////////////////////////////////UPDATE A FERTILIZER
// 	// var fer model.Fertilizer
// 	// fer.ID = "699ea3f3-3a48-4d15-8554-0094e098645e"
// 	// fer.Stock= 20
// 	// err := fertilizerUseCase.SaveData(&fer)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }

// 	// /////////////////////////////////DELETE A FERTILIZER
// 	// ferId :="699ea3f3-3a48-4d15-8554-0094e098645e"
// 	// err := fertilizerUseCase.DeleteData(ferId)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }
// }

// /////////////////////////SOAL NOMOR 4
// func FertilizerPrices() {
// 	db := CreateConnect()

// 	fPRepo := repository.NewFPRepository(db)
// 	fPUseCase := usecase.NewFertilizerPricesUseCase(fPRepo)

// 	// //////////////////////////CREATE A FERTILIZER PRICE
// 	fertilizerPrice := model.Fertilizer_Prices{
// 		BaseModel: model.BaseModel{
// 			CreatedBy: "Indira",
// 		},
// 		Fertilizer: model.Fertilizer{
// 			Name:  "Urea Sehat Sentosa",
// 			Stock: 100,
// 		},
// 		FertilizerID: "5886e3e7-93ac-4314-8ad7-91a68e0cc914",
// 		IsActive:     true,
// 		Price:        10000,
// 	}
// 	err := fPUseCase.Create(fertilizerPrice)
// 	if err != nil {
// 		panic(err)
// 	}

// 	// //////////////////////////////GET A FERTILIZER PRICE
// 	// fertilizerId := "699ea3f3-3a48-4d15-8554-0094e098645e"
// 	// singleFp, err := fPUseCase.FindById(fertilizerId)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }
// 	// fmt.Println("Id: ", singleFp.ID)
// 	// fmt.Println("Name: ", singleFp.Name)
// 	// fmt.Println("Created by: ", singleFp.CreatedBy)

// 	//////////////////////////////////GET ALL FERTILIZER PRICE
// 	// listOfFp, err := fPUseCase.FindAll()
// 	// if err != nil {
// 	// 	panic(err)
// 	// } else {
// 	// 	for _, v := range listOfFp {
// 	// 		fmt.Println(v)
// 	// 	}
// 	// }

// 	// /////////////////////////////////UPDATE A FERTILIZER PRICE
// 	// var fertilizerPrice model.Fertilizer_Prices
// 	// fertilizerPrice.ID = "5886e3e7-93ac-4314-8ad7-91a68e0cc914"
// 	// fertilizerPrice.IsActive = false
// 	// err := fPUseCase.SaveData(&fertilizerPrice)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }

// 	// /////////////////////////////////DELETE A FERTILIZER PRICE
// 	// fPId :="699ea3f3-3a48-4d15-8554-0094e098645e"
// 	// err := fertilizerPrice.DeleteData(fPId)
// 	// if err != nil {
// 	// 	panic(err)
// 	// }
// }

// /////////////////////////SOAL NOMOR 5 dan 6
// func FertilizerTransaction() {
// 	db := CreateConnect()
// 	fertilizerUseCase := usecase.NewFertilizerUseCase(repository.NewFertilizerRepository(db))
// 	billUseCase := usecase.NewBillUseCase(repository.NewBillRepository(db))
// 	fpUseCase := usecase.NewFertilizerPricesUseCase(repository.NewFPRepository(db))
// 	billDetailsUseCase := usecase.NewBillDetailsUseCase(repository.NewBillDetailsRepository(db))


// 	// no 5
// 	farmerId := "08bb64be-7a80-4751-9439-e9e32e869166"
// 	fertilizerId := "45bbd67c-9cac-4aa2-ae06-f977d86808ca"
// 	fertilizerPriceId := "f316ed86-9447-4bfc-9ba1-6f2dbe8a389f"
// 	singleFertilizer, err := fertilizerUseCase.FindById(fertilizerId)
// 	singleFertilizerPrice, err := fpUseCase.FindById(fertilizerPriceId)

// 	newBill := model.Bill{
// 		Date:        time.Now(),
// 		FarmerID:    farmerId,
// 		BillDetails: []model.BillDetails{},
// 	}
// 	err = billUseCase.Create(&newBill)
// 	if err != nil {
// 		panic(err)
// 	}

// 	bought := 3
// 	newBillDetail := model.BillDetails{
// 		FertilizerPriceID: singleFertilizerPrice.FertilizerID,
// 		Qty:               bought,
// 		BillID: newBill.ID,
// 	}
// 	err = billDetailsUseCase.Create(&newBillDetail)
// 	if err != nil {
// 		panic(err)
// 	}

// 	singleFertilizer.Stock -= bought
// 	err = fertilizerUseCase.SaveData(singleFertilizer)
// 	if err != nil {
// 		panic(err)
// 	}

// 	// no 6
// 	fmt.Println("Transaction is successfully created.")
// 	fmt.Println("Farmer ID: ", newBill.FarmerID)
// 	fmt.Println("Date: ", newBill.CreatedAt)
// 	fmt.Println("Quantity: ",newBillDetail.Qty)
// }

// func TotalSales() {
// 	db := CreateConnect()
// 	billUseCase := usecase.NewBillUseCase(repository.NewBillRepository(db))

// 	// by month
// 	filterby := "month"
// 	res, err := billUseCase.FilterSalesByMonth(filterby)
// 	if err != nil {
// 		panic(err)
// 	} else {
// 		for _, v := range res {
// 			fmt.Println(v)
// 		}
// 	}

// 	// by day
// 	filterby = "day"
// 	res1, err := billUseCase.FilterSalesByDay(filterby)
// 	if err != nil {
// 		panic(err)
// 	} else {
// 		for _, v := range res1 {
// 			fmt.Println(v)
// 		}
// 	}

// 	// by year
// 	filterby = "year"
// 	res2, err := billUseCase.FilterSalesByYear(filterby)
// 	if err != nil {
// 		panic(err)
// 	} else {
// 		for _, v := range res2 {
// 			fmt.Println(v)
// 		}
// 	}
// }

// func CreateConnect() *gorm.DB {
// 	c, err := config.NewConfig()
// 	if err != nil {
// 		panic(err)
// 	}

// 	newDbConn, err := config.NewDbConnection(c)
// 	if err != nil {
// 		panic(err)
// 	} else {
// 		fmt.Println("Success Get Connection")
// 	}

// 	return newDbConn.Conn()

// }
