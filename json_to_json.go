package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type ClientBitrix struct {
	ID             string `json:"ID"`
	TIMESTAMP_X    string `json:"TIMESTAMP_X"`
	EMAIL          string `json:"EMAIL"`
	NAME           string `json:"NAME,omitempty"`
	LAST_NAME      string `json:"LAST_NAME,omitempty"`
	SECOND_NAME    string `json:"SECOND_NAME,omitempty"`
	PERSONAL_PHONE string `json:"PERSONAL_PHONE,omitempty"`
}

type UtfBitrix struct {
	VALUE_ID   string `json:"VALUE_ID"`
	UF_COMPANY string `json:"UF_COMPANY"`
	UF_INN     string `json:"UF_INN"`
	UF_OGRN    string `json:"UF_OGRN"`
	UF_KPP     string `json:"UF_KPP"`
	UF_OKPO    string `json:"UF_OKPO"`
	UF_ADDRESS string `json:"UF_ADDRESS"`
}

type ClientCms struct {
	Email         string
	Tel           string
	Company_name  string
	Legal_address string
	Inn           string
	Kpp           string
	Ogrn          string
	Okpo          string
	Created_at    string
}

func main() {

	// читаем первый файл
	bitrix_json_client, err := os.ReadFile("b_user.json")
	if err != nil {
		panic(err)
	}

	var clients []ClientBitrix
	err = json.Unmarshal(bitrix_json_client, &clients)
	if err != nil {
		panic(err)
	}

	//читаем втарой файл
	bitrix_json_fild, err := os.ReadFile("b_uts_user.json")
	if err != nil {
		panic(err)
	}

	var clients_fild []UtfBitrix
	err = json.Unmarshal(bitrix_json_fild, &clients_fild)
	if err != nil {
		panic(err)
	}
	// создаем map для поиска
	clients_fild_map := make(map[string]UtfBitrix)
	for _, sub := range clients_fild {
		clients_fild_map[sub.VALUE_ID] = sub
	}

	clientArray := make([]ClientCms, 0, len(clients))
	for _, p := range clients {
		res := ClientCms{
			Email:      p.EMAIL,
			Tel:        p.PERSONAL_PHONE,
			Created_at: p.TIMESTAMP_X,
		}

		// Если есть соответствующая запись во второй структуре
		if sub, ok := clients_fild_map[p.ID]; ok {
			res.Company_name = sub.UF_COMPANY
			res.Legal_address = sub.UF_ADDRESS
			res.Inn = sub.UF_INN
			res.Kpp = sub.UF_KPP
			res.Ogrn = sub.UF_OGRN
			res.Okpo = sub.UF_OKPO
		}

		clientArray = append(clientArray, res)
	}

	result, _ := json.MarshalIndent(clientArray, "", "  ")
	os.WriteFile("output.json", result, 0644)

	fmt.Println("Готово! Клиентов получилось:", len(clientArray))
}
