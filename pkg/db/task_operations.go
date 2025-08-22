package db

// AddTask добавляет новую задачу в базу данных
func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`

	res, err := GetDB().Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}

// GetTaskByID возвращает задачу по ID
func GetTaskByID(id int64) (*Task, error) {
	query := `SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`
	row := GetDB().QueryRow(query, id)

	var task Task
	err := row.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return nil, err
	}

	return &task, nil
}

// UpdateTask обновляет существующую задачу
func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?`
	_, err := GetDB().Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	return err
}

// DeleteTask удаляет задачу по ID
func DeleteTask(id int64) error {
	query := `DELETE FROM scheduler WHERE id = ?`
	_, err := GetDB().Exec(query, id)
	return err
}
