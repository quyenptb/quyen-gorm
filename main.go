package main

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"strings"

	_ "github.com/mattn/go-sqlite3"
)


type Engine struct {
	DB *sql.DB
}

//tạo kết nối từ driver tới dataSource
//vd: Open("sqlite3", "test.db")
func Open(driverName string, dataSourceName string) (*Engine, error) {
	db, err := sql.Open(driverName, dataSourceName)

	if err != nil {
		return nil, err
	}

	err = db.Ping() //db.Ping sẽ trả về lỗi nếu nó không connect được
	if err == nil {
		return nil, err
	}
	
	//tạo engine rồi trả về
	engine := &Engine{DB: db}
	return engine, nil

}



//lấy thông tin kiểu dữ liệu type của đối tượng
func GetTypeInfo(obj interface{}) reflect.Type {

	t := reflect.TypeOf(obj)

	if t.Kind() == reflect.Ptr {
		t = t.Elem() //reflect.Type.Elem() lấy type của element -> Tính là type nguyên bản
	}

	return t
}

func GetValueInfo(obj interface{}) reflect.Value {

	v := reflect.ValueOf(obj)

	if v.Kind() == reflect.Ptr {
		v = v.Elem() //reflect.Type.Elem() lấy type của element -> Tính là type nguyên bản
	}

	return v
}


//Chuyển Struct thành câu lệnh INSERT SQL.
//obj là một con trỏ tới &User{}
func generateInsertSQL(obj interface{}) (string, []interface{}) {


	t := GetTypeInfo(obj) //Lấy reflect.Type 

	v := reflect.ValueOf(obj) //lấy hết value ra

	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	var columns []string
	var placeholders []string //dùng cho ?
	var args []interface{} //dùng cho các giá trị sẽ được truyền vào

	tableName := t.Name() //tên struct là tên bảng

	for i:= 0; i < t.NumField(); i++ {
		fieldName := t.Field(i).Name
		fieldValue := v.Field(i).Interface() //Lấy giá trị thực tế

		if fieldName == "ID" {
			continue //giả định id là tự tăng mà nên ta bỏ qua
		}

		columns = append(columns, fieldName) //thêm tên trường vào
		placeholders = append(placeholders, "?") //thêm 1 dấu ? vào
		args = append(args, fieldValue) //thêm giá trị vào danh sách tham số


		columnsString := strings.Join(columns, ", ")
		placeholdersString := strings.Join(placeholders, ", ")

		/*
		Ví dụ: columns = {"Name", "Age", "Role"} -> columnsString = "Name, Age, Role"
		       placeholders = {"?", "?", "?"} -> placeholdersString = "?, ?, ?"
			   args = {"Quyen", "19", "Student"} -> argsString = "Quyen, 19, Student"

			   -> sql = "INSERT INTO PERSON(Name, Age, Role) VALUES (?, ?, ?)"
		*/

		sql := fmt.Sprintf("INSERT INTO %s (%s) VALUES %s", tableName, columnsString, placeholdersString)

		



	}
	return sql, args

}


func generateDeleteSQL(obj interface{}) (string, error) {
    t := GetTypeInfo(obj)
    tableName := t.Name()

    for i := 0; i < t.NumField(); i++ {
        field := t.Field(i)
        if field.Name == "ID" {
            tag := field.Tag.Get("gorm")
            colName := field.Name
            if strings.HasPrefix(tag, "column:") {
                colName = strings.TrimPrefix(tag, "column:")
            }
            sql := fmt.Sprintf("DELETE FROM %s WHERE %s = ?", tableName, colName)
            return sql, nil
        }
    }

    return "", errors.New("no ID field found")
}

func generateUpdateSQL(obj interface{}) (string, []interface{}) {
    t := GetTypeInfo(obj)
    v := GetValueInfo(obj)

    tableName := t.Name()

    var args []interface{}
    var setParts []string

    for i := 0; i < t.NumField(); i++ {
        field := t.Field(i)

        tag := field.Tag.Get("gorm")
        colName := field.Name        
        if strings.HasPrefix(tag, "column:") {
                colName = strings.TrimPrefix(tag, "column:")
        }

        if colName == "id" || field.Name == "ID" {
            continue
        }
        
        args = append(args, v.Field(i).Interface())
        setParts = append(setClause, fmt.Sprintf("%s = ?", colName))

        setClause := strings.Join(setParts, ", ")

        sql := fmt.Sprintf("UPDATE %s SET %s", tableName, setClause)

        return sql, args
    
}
}


func (s *Session) UpdateById(id int, obj interface{}) error {
    //lấy id từ table
    //gắn vào chain where clause
    //update

    sql, args := generateUpdateSQL(obj)

    t := GetTypeInfo(obj)

    tableName := t.Name()

    for i:= 0; i < t.NumField(); i++ {
        field := t.Field(i)

        tag := field.Tag.Get("gorm")
        colName := field.Name        
        if strings.HasPrefix(tag, "column:") {
                colName = strings.TrimPrefix(tag, "column:")
        }

        if strings.EqualFold(colName, "id") {
            s.Where(fmt.Sprintf("%s = ?", colName), id)
            break            
        }

        if s.WhereClause != "" {
            sql += " WHERE " + s.WhereClause
            args = append(args, s.WhereArgs...)
            }   

        _, err := s.Engine.DB.Exec(sql, args...)
        return err       

    }





}

func (s *Session) Update(obj interface{}) error {
    sql, args := generateUpdateSQL(obj)

    if s.WhereClause != "" {
        sql += "WHERE" + s.WhereClause
        args = append(args, s.WhereArgs...)
    }   

    _, err := s.Engine.DB.Exec(sql, args...)

    return err

}







func (e *Engine) Create(obj interface{}) error {
	sql, args := generateInsertSQL(obj)

	result, err := e.DB.Exec(sql, args...)

	if err != nil {
		return err
	}

	newID, _ := result.LastInsertId()

	//Cập nhật ID vào lại struct gốc: Đây là phần khó nhất, 
	//vì chúng ta phải dùng Reflection để tìm và gán giá trị cho trường ID của struct đầu vào (obj).

	//get type, get value -> vòng qua element -> if field = id -> gán value cho nó

	/* Cách 1: Cách thô
	t := GetTypeInfo(obj)
	v := reflect.ValueOf(obj)

	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}


	for i:= 0; i < t.NumField(); i++ {
		if (t.Field(i).Name() == "ID") {
			v.Field(i).SetInt(newID)
			break
		}
	}
		*/
	//Cách 2:
	v := reflect.ValueOf(obj)

	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}

	idField := v.FieldByName("ID")
	if idField.IsValid() && idField.CanSet() {
		if idField.Kind() == reflect.Int || idField.Kind() == reflect.Int64 {
			idField.SetInt(newID)
		}

	}

	


	return nil
	
 }

 // Hàm helper tổng quát row -> struct
func MapRowsToStructSlice(rows *sql.Rows, dest interface{}) error {
    // 1. Lấy kiểu và giá trị gốc của dest
    destVal := reflect.ValueOf(dest)
    if destVal.Kind() != reflect.Ptr || destVal.Elem().Kind() != reflect.Slice {
        return fmt.Errorf("dest must be a pointer to a slice")
    }

    sliceVal := destVal.Elem()
    elemType := sliceVal.Type().Elem() // kiểu phần tử: User

    // 2. Lấy tên các cột từ rows
    colNames, err := rows.Columns()
    if err != nil {
        return err
    }

    for rows.Next() {
        // 3. Tạo struct rỗng
        newElemPtr := reflect.New(elemType) // *User
        newElem := newElemPtr.Elem()        // User{}

        // 4. Tạo slice chứa địa chỉ các trường
        fieldPtrs := make([]interface{}, len(colNames))
        for i := range colNames {
            if i >= newElem.NumField() {
                return fmt.Errorf("column count exceeds struct field count")
            }
            fieldPtrs[i] = newElem.Field(i).Addr().Interface()
        }

        // 5. Gán dữ liệu từ dòng vào struct
        if err := rows.Scan(fieldPtrs...); err != nil {
            return err
        }

        // 6. Thêm struct vào slice
        sliceVal.Set(reflect.Append(sliceVal, newElem))
    }

    return rows.Err()
}


func (s *Session) Find(obj interface{}) error {
    // var users []User{}
    // e.find(&users)
    // obj là &[]User{các user} (địa chỉ của 1 slice of User)
    // obj có type là con trỏ, *[]User

    t := GetTypeInfo(obj) // -> gỡ con trỏ của obj ra, còn lại []User -> t là []User
    v := GetValueInfo(obj)

    t = t.Elem()           // gỡ slice []User ra còn lại User
    tableName := t.Name()  // User

    sql := fmt.Sprintf("SELECT * FROM %s", tableName)
    if s.WhereClause != "" {
        sql += " WHERE " + s.WhereClause
    }
    if s.OrderByClause != "" {
        sql += " ORDER BY " + s.OrderByClause
    }
    if s.LimitClause != "" {
        sql += " LIMIT " + s.LimitClause
    }

    rows, err := s.Engine.DB.Query(sql, s.WhereArgs...)
    if err != nil {
        return err
    }
    defer rows.Close() // luôn phải đóng vì connetion đang mở?

    // lấy tên các cột
    colNames, err := rows.Columns()
    if err != nil {
        return err
    }

    for rows.Next() {
        /* t là User 
           reflect.New(User) → tạo một con trỏ tới kiểu User → newPtr là *User (kiểu reflect.Value)
        */
        newPtrValue := reflect.New(t)      // *User
        newValue := newPtrValue.Elem()     // gỡ con trỏ ra, còn User

        // tạo slice
        /*
           rows.Scan(...) cần một slice of address để gán dữ liệu vào   
           Mỗi phần tử trong fieldPtrs là address của một trường trong struct
           Vd: struct User có Name (địa chỉ là A), Age (địa chỉ là B) và Role (địa chỉ là C) thì 
           fieldPtrs lưu A, B, C đó
        */
        fieldPtrs := make([]interface{}, len(colNames)) // tạo slice rỗng of interface, độ dài đúng bằng số columns


		fieldMap := make(map[string]int) //tag -> vị trí trong col
        for i := 0; i < t.NumField(); i++ { //đi qua 1 lượt từng trường trong struct gửi vào để lấy tag, và vị trí của nó trong struct đó
            field := t.Field(i)
            tag := field.Tag.Get("gorm")
            colName := field.Name // mặc định

            if strings.HasPrefix(tag, "column:") {
                colName = strings.TrimPrefix(tag, "column:")
    }

        fieldMap[colName] = i
}



    for i, colName := range colNames { //lặp qua từng trường của sql
        if fieldIndex, ok := fieldMap[colName]; ok { //bóc ra vị trí chính xác của colName đó trong struct luôn
					// Sai nha: fieldPtrs = append(fieldPtrs, newValue.Field(i).Addr().Interface()) vì nó sẽ tự tăng giá trị slice lên không cần thiết
            // Addr() → lấy địa chỉ vùng nhớ của trường
            // .Interface() → chuyển thành interface{} để rows.Scan() hiểu
            fieldPtrs[i] = newValue.Field(fieldIndex).Addr().Interface() 
    }
}


        if err := rows.Scan(fieldPtrs...); err != nil {
            return err
        }

        newV := reflect.Append(v, newValue)
        v.Set(newV)
    }

    return nil
}

func (s *Session) FindById(id int, obj interface{}) error {
	s.Where("ID", id)

	s.First(obj)

    return nil
}


func (s *Session) Delete(int id, obj interface{}) error {

	sql, err := generateDeleteSQL(obj)
if err != nil {
    return err
}


	if result, err := s.Engine.DB.Exec(sql, id); err != nil {
		return err
	}

	return nil

	

}









//hàm First nó nhận 1 struct chứ không phải slice of struct
func (s *Session) First(obj interface{}) error {
    s.LimitClause = 1

    t := GetTypeInfo(obj) // -> gỡ con trỏ của obj ra, còn lại []User -> t là []User
    v := GetValueInfo(obj) // -> 
    tableName := t.Name()  // User

    sql := fmt.Sprintf("SELECT * FROM %s", tableName)
    if s.WhereClause != "" {
        sql += " WHERE " + s.WhereClause
    }
    if s.OrderByClause != "" {
        sql += " ORDER BY " + s.OrderByClause
    }
    
	
	sql += " LIMIT " + s.LimitClause    

    rows, err := s.Engine.DB.Query(sql, s.WhereArgs...)
    if err != nil {
        return err
    }
    defer rows.Close() // luôn phải đóng vì connetion đang mở?

    // lấy tên các cột
    colNames, err := rows.Columns()
    if err != nil {
        return err
    }

    if rows.Next() {
        newPtrValue := reflect.New(t)      // *User
        newValue := newPtrValue.Elem()     // gỡ con trỏ ra, còn User

        fieldPtrs := make([]interface{}, len(colNames)) // tạo slice rỗng of interface, độ dài đúng bằng số columns

        
for i, colName := range colNames {
    for j := 0; j < t.NumField(); j++ {
        field := t.Field(j)
        tag := field.Tag.Get("gorm")
        sqlName := field.Name // mặc định

        if strings.HasPrefix(tag, "column:") {
            sqlName = strings.TrimPrefix(tag, "column:")
        }

        if sqlName == colName {
            fieldPtrs[i] = newValue.Field(j).Addr().Interface()
            break
        }
    }
}


	

        if err := rows.Scan(fieldPtrs...); err != nil {
            return err
        }

        v.Set(newValue)
    }

    return nil
}




	type Session struct {
	Engine *engine

	WhereClause string //Lưu chuỗi where, vd: "age > ? AND name = ?"

	WhereArgs []interface{} //tham số của WhereClause phía trên, ví dụ []interface{}{18, "Quyen"}

	LimitClause string

	OrderByClause string


}

func (e *Engine) NewSession() *Session {
	return &Session{Engine: e}
}

/* Cách dùng:
users := []User{}
err := engine.NewSession().
    Where("age > ? AND name = ?", 18, "Quyen").
    Find(&users)
*/

func (s *Session) Where(cond string, args ...interface{}) *Session {
    if s.WhereClause != "" {
        s.WhereClause += " AND "
    }
    s.WhereClause += cond
    s.WhereArgs = append(s.WhereArgs, args...)
    return s
}


func (s *Session) Limit(limit int) *Session {
	s.LimitClause := fmt.Sprintf("LIMIT %s", limit)
	return s
}

func (s *Session) OrderBy(OrderByClause string) *Session {
	s.OrderByClause = OrderByClause
	return s
}


func main {

}