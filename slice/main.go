package main

import "fmt"

func main() {
	var ids []int
	var names []string
	var prices []float64
	var nextID int = 1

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

			ids = append(ids, nextID)
			names = append(names, name)
			prices = append(prices, price)
			nextID++

			fmt.Println(" Đã thêm món thành công!")

		case 2:
			var id int
			fmt.Print("Nhập ID món cần sửa: ")
			fmt.Scan(&id)
			index := -1
			for i := 0; i < len(ids); i++ {
				if ids[i] == id {
					index = i
					break
				}
			}
			if index == -1 {
				fmt.Println(" Không tìm thấy món có ID đó.")
			} else {
				fmt.Print("Nhập tên mới: ")
				fmt.Scan(&names[index])
				fmt.Print("Nhập giá mới: ")
				fmt.Scan(&prices[index])
				fmt.Println(" Đã cập nhật món thành công!")
			}

		case 3:
			var id int
			fmt.Print("Nhập ID món cần xóa: ")
			fmt.Scan(&id)
			index := -1
			for i := 0; i < len(ids); i++ {
				if ids[i] == id {
					index = i
					break
				}
			}
			if index == -1 {
				fmt.Println(" Không tìm thấy món có ID đó.")
			} else {
				ids = append(ids[:index], ids[index+1:]...)
				names = append(names[:index], names[index+1:]...)
				prices = append(prices[:index], prices[index+1:]...)
				fmt.Println(" Đã xóa món thành công!")
			}

		case 4:
			if len(ids) == 0 {
				fmt.Println("Menu trống!")
			} else {
				fmt.Println("\n----- MENU HIỆN TẠI -----")
				for i := 0; i < len(ids); i++ {
					fmt.Printf("ID: %d | Tên: %s | Giá: %.2f\n", ids[i], names[i], prices[i])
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
