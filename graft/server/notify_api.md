# server/notify_api.go

- notifyChannelDTO · struct · L24-L40 — notifyChannelDTO
- notifyDeliveryDTO · struct · L43-L61 — notifyDeliveryDTO
- toNotifyChannelDTO · function · L63-L88 — func toNotifyChannelDTO(ch *db.NotificationChannel) notifyChannelDTO
- toNotifyDeliveryDTO · function · L90-L114 — func toNotifyDeliveryDTO(dl *db.NotificationDelivery) notifyDeliveryDTO
- notifyMeta · method · L119-L150 — func (s *Server) notifyMeta(w http.ResponseWriter, r *http.Request)
- notifyListChannels · method · L152-L167 — func (s *Server) notifyListChannels(w http.ResponseWriter, r *http.Request)
- notifyChannelRequest · struct · L174-L182 — notifyChannelRequest
- notifyCreateChannel · method · L184-L237 — func (s *Server) notifyCreateChannel(w http.ResponseWriter, r *http.Request)
- notifyUpdateChannel · method · L239-L348 — func (s *Server) notifyUpdateChannel(w http.ResponseWriter, r *http.Request)
- notifyDeleteChannel · method · L350-L365 — func (s *Server) notifyDeleteChannel(w http.ResponseWriter, r *http.Request)
- notifyTestChannel · method · L376-L421 — func (s *Server) notifyTestChannel(w http.ResponseWriter, r *http.Request)
- notifyTestMessage · function · L426-L439 — func notifyTestMessage(baseURL string) notify.Message
- notifierBaseURL · method · L442-L445 — func (s *Server) notifierBaseURL(pg *db.DB) string
- notifyListDeliveries · method · L447-L471 — func (s *Server) notifyListDeliveries(w http.ResponseWriter, r *http.Request)
- notifyRetryDelivery · method · L473-L488 — func (s *Server) notifyRetryDelivery(w http.ResponseWriter, r *http.Request)
- notifyChannelLookupErr · function · L492-L498 — func notifyChannelLookupErr(w http.ResponseWriter, err error)
- applyTo · method · L500-L527 — func (req notifyChannelRequest) applyTo(ch *db.NotificationChannel) error
