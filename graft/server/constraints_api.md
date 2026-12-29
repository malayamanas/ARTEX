# server/constraints_api.go

- constraintInjectPlanner · method · L25-L27 — func (s *Server) constraintInjectPlanner() bool
- constraintInjectWorker · method · L29-L31 — func (s *Server) constraintInjectWorker() bool
- listConstraints · method · L34-L46 — func (s *Server) listConstraints(w http.ResponseWriter, r *http.Request)
- addConstraint · method · L49-L71 — func (s *Server) addConstraint(w http.ResponseWriter, r *http.Request)
- editConstraint · method · L74-L100 — func (s *Server) editConstraint(w http.ResponseWriter, r *http.Request)
- deleteConstraint · method · L103-L125 — func (s *Server) deleteConstraint(w http.ResponseWriter, r *http.Request)
- normalizeConstraintKind · function · L128-L134 — func normalizeConstraintKind(k string) string
- constraintDTOs · function · L137-L149 — func constraintDTOs(in []db.Constraint) []ConstraintDTO
- decodeConstraintBody · function · L151-L171 — func decodeConstraintBody(w http.ResponseWriter, r *http.Request) (kind, text string, ok bool)
