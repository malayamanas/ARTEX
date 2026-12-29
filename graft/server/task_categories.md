# server/task_categories.go

- taskCategoryRequest · struct · L17-L19 — taskCategoryRequest
- decodeTaskCategoryRequest · function · L21-L42 — func decodeTaskCategoryRequest(w http.ResponseWriter, r *http.Request) (*taskCategoryRequest, bool)
- writeTaskCategoryError · function · L44-L55 — func writeTaskCategoryError(w http.ResponseWriter, err error)
- pgListTaskCategories · method · L57-L68 — func (s *Server) pgListTaskCategories(w http.ResponseWriter, _ *http.Request)
- pgCreateTaskCategory · method · L70-L85 — func (s *Server) pgCreateTaskCategory(w http.ResponseWriter, r *http.Request)
- pgRenameTaskCategory · method · L87-L103 — func (s *Server) pgRenameTaskCategory(w http.ResponseWriter, r *http.Request)
- pgDeleteTaskCategory · method · L105-L121 — func (s *Server) pgDeleteTaskCategory(w http.ResponseWriter, r *http.Request)
- parseCategoryIDField · function · L127-L141 — func parseCategoryIDField(w http.ResponseWriter, raw json.RawMessage) (*int64, bool)
- updateTaskCategory · method · L143-L167 — func (s *Server) updateTaskCategory(w http.ResponseWriter, r *http.Request)
- batchCategoryItem · struct · L171-L175 — batchCategoryItem
- updateTasksCategoryBatch · method · L181-L241 — func (s *Server) updateTasksCategoryBatch(w http.ResponseWriter, r *http.Request)
