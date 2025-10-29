package main

import "fmt"

func main() {
	menuNames := make(map[int]string)
	menuPrices := make(map[int]float64)
	nextID := 1

	for {
		fmt.Println("\n===== COFFEE SHOP MANAGEMENT =====")
		fmt.Println("1. Thêm món mới")
		fmt.Println("2. Sửa món")
		fmt.Println("3. Xóa món")
		fmt.Println("4. Hiển thị menu")
		fmt.Println("5. Thoát")
		fmt.Print("Chọn: ")

		var choice int
		fmt.Scan(&choice)

		switch choice {
		case 1:
			var name string
			var price float64
			fmt.Print("Nhập tên món: ")
			fmt.Scan(&name)
			fmt.Print("Nhập giá: ")
			fmt.Scan(&price)

			menuNames[nextID] = name
			menuPrices[nextID] = price
			nextID++
			fmt.Println(" Đã thêm món thành công!")

		case 2:
			var id int
			fmt.Print("Nhập ID món cần sửa: ")
			fmt.Scan(&id)
			if _, ok := menuNames[id]; ok {
				var newName string
				var newPrice float64
				fmt.Print("Nhập tên mới: ")
				fmt.Scan(&newName)
				fmt.Print("Nhập giá mới: ")
				fmt.Scan(&newPrice)
				menuNames[id] = newName
				menuPrices[id] = newPrice
				fmt.Println(" Đã cập nhật món thành công!")
			} else {
				fmt.Println(" Không tìm thấy món có ID đó.")
			}

		case 3:
			var id int
			fmt.Print("Nhập ID món cần xóa: ")
			fmt.Scan(&id)
			if _, ok := menuNames[id]; ok {
				delete(menuNames, id)
				delete(menuPrices, id)
				fmt.Println(" Đã xóa món thành công!")
			} else {
				fmt.Println(" Không tìm thấy món có ID đó.")
			}

		case 4:
			if len(menuNames) == 0 {
				fmt.Println("Menu trống!")
			} else {
				fmt.Println("\n----- MENU HIỆN TẠI -----")
				for id, name := range menuNames {
					fmt.Printf("ID: %d | Tên: %s | Giá: %.2f\n", id, name, menuPrices[id])
				}
			}

		case 5:
			fmt.Println(" Thoát chương trình. Tạm biệt!")
			return

		default:
			fmt.Println(" Lựa chọn không hợp lệ.")
		}
	}
}
