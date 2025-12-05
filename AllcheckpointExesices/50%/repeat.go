package main
import("fmt")
func tosnackcase(s string)string{
	res:=""
	res+=string(s[0])
	for _,char:=range s[1:]{

		if char>='A'&&char<='Z'{
			res+=string('_')
		}
		res+=string(char)
	}
	return res
}
func checkcamelcase(s string)bool{
	for i:=0;i<len(s);i++{
		if !(s[i]>='a'&&s[i]<='z'||s[i]>='A'&&s[i]<='Z'){
			return false
		}else if s[i]>='A'&&s[i]<='Z'&&s[i+1]>='A'&&s[i+1]<='Z'{
			return false
		}else if s[len(s)-1]>='A'&&s[len(s)-1]<='Z'{
			return false
		}
	}
	return true
}
func CamelToSnakeCase(s string) string {
	if s==""{
		return ""
	}
	if !checkcamelcase(s){
		return s
	}
	if checkcamelcase(s){
	 return tosnackcase(s)
	}
	return "sur thawa"
}
func main() {
	fmt.Println(CamelToSnakeCase("HelloWorld"))
	fmt.Println(CamelToSnakeCase("helloWorld"))
	fmt.Println(CamelToSnakeCase("camelCase"))
	fmt.Println(CamelToSnakeCase("CAMELtoSnackCASE"))
	fmt.Println(CamelToSnakeCase("camelToSnakeCase"))
	fmt.Println(CamelToSnakeCase("hey2"))
}
