package constants

// Названия ролей - соответствуют строкам в таблице roles (колонка name).
// Используй эти константы вместо строк-литералов при проверках вроде
// if user.RoleName == constants.RoleAdmin { ... } - меньше шанс опечататься.
const (
	RoleAdmin   = "admin"
	RoleSupport = "support"
	RoleUser    = "user"
)