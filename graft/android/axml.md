# android/axml.go

- xmlNode · struct · L30-L35 — xmlNode
- parseXMLDocument · function · L40-L46 — func parseXMLDocument(data []byte) (*xmlNode, error)
- parsePlainXML · function · L48-L96 — func parsePlainXML(data []byte) (*xmlNode, error)
- parseBinaryXML · function · L98-L179 — func parseBinaryXML(data []byte) (*xmlNode, error)
- parseStringPool · function · L181-L234 — func parseStringPool(chunk []byte) ([]string, error)
- readVarLen8 · function · L236-L248 — func readVarLen8(b []byte) (int, int)
- readVarLen16 · function · L250-L262 — func readVarLen16(b []byte) (int, int)
- parseStartElement · function · L264-L300 — func parseStartElement(chunk []byte, headerSize int, strs []string, resIDs []uint32) (*xmlNode, error)
- stringAt · function · L302-L307 — func stringAt(strs []string, idx uint32) string
- resIDAt · function · L309-L314 — func resIDAt(resIDs []uint32, idx uint32) uint32
- formatTypedValue · function · L317-L345 — func formatTypedValue(strs []string, rawIndex uint32, dataType byte, data uint32) string
- androidAttrName · function · L350-L430 — func androidAttrName(resID uint32) string
- walkXML · function · L433-L441 — func walkXML(n *xmlNode, fn func(*xmlNode))
