package metrics

// extractServiceName извлекает имя сервиса из полного пути метода
func extractServiceName(method string) string {
	if len(method) > 0 && method[0] == '/' {
		method = method[1:]
	}

	// Находим первую точку
	for i, char := range method {
		if char == '.' {
			return method[:i]
		}
	}

	return "unknown"
}
