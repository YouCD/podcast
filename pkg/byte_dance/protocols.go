package byte_dance

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"math"

	"github.com/gorilla/websocket"
)

type (
	// EventType defines the event type which determines the event of the message.
	EventType int32
	// MsgType defines message type which determines how the message will be
	// serialized with the protocol.
	MsgType uint8
	// MsgTypeFlagBits defines the 4-bit message-type specific flags. The specific
	// values should be defined in each specific usage scenario.
	MsgTypeFlagBits uint8
	// VersionBits defines the 4-bit version type.
	VersionBits uint8
	// HeaderSizeBits defines the 4-bit header-size type.
	HeaderSizeBits uint8
	// SerializationBits defines the 4-bit serialization method type.
	SerializationBits uint8
	// CompressionBits defines the 4-bit compression method type.
	CompressionBits uint8
)

const (
	MsgTypeFlagNoSeq       MsgTypeFlagBits = 0     // Non-terminal packet with no sequence
	MsgTypeFlagPositiveSeq MsgTypeFlagBits = 0b1   // Non-terminal packet with sequence > 0
	MsgTypeFlagLastNoSeq   MsgTypeFlagBits = 0b10  // last packet with no sequence
	MsgTypeFlagNegativeSeq MsgTypeFlagBits = 0b11  // last packet with sequence < 0
	MsgTypeFlagWithEvent   MsgTypeFlagBits = 0b100 // Payload contains event number (int32)
)

const (
	Version1 VersionBits = iota + 1
	Version2
	Version3
	Version4
)

const (
	HeaderSize4 HeaderSizeBits = iota + 1
	HeaderSize8
	HeaderSize12
	HeaderSize16
)

const (
	SerializationRaw    SerializationBits = 0
	SerializationJSON   SerializationBits = 0b1
	SerializationThrift SerializationBits = 0b11
	SerializationCustom SerializationBits = 0b1111
)

const (
	CompressionNone   CompressionBits = 0
	CompressionGzip   CompressionBits = 0b1
	CompressionCustom CompressionBits = 0b1111
)

const (
	MsgTypeInvalid              MsgType = 0
	MsgTypeFullClientRequest    MsgType = 0b1
	MsgTypeAudioOnlyClient      MsgType = 0b10
	MsgTypeFullServerResponse   MsgType = 0b1001
	MsgTypeAudioOnlyServer      MsgType = 0b1011
	MsgTypeFrontEndResultServer MsgType = 0b1100
	MsgTypeError                MsgType = 0b1111

	MsgTypeServerACK = MsgTypeAudioOnlyServer
)

func (t MsgType) String() string {
	switch t {
	case MsgTypeFullClientRequest:
		return "MsgType_FullClientRequest"
	case MsgTypeAudioOnlyClient:
		return "MsgType_AudioOnlyClient"
	case MsgTypeFullServerResponse:
		return "MsgType_FullServerResponse"
	case MsgTypeAudioOnlyServer:
		return "MsgType_AudioOnlyServer" // MsgTypeServerACK
	case MsgTypeError:
		return "MsgType_Error"
	case MsgTypeFrontEndResultServer:
		return "MsgType_FrontEndResultServer"
	default:
		return fmt.Sprintf("MsgType_(%d)", t)
	}
}

const (
	// Default event, applicable for scenarios not using events or not requiring event transmission,
	// or for scenarios using events, non-zero values can be used to validate event legitimacy

	EventType_None EventType = 0

	// 1 ~ 49 for upstream Connection events

	EventType_StartConnection  EventType = 1
	EventType_StartTask        EventType = 1 // Alias of "StartConnection"
	EventType_FinishConnection EventType = 2
	EventType_FinishTask       EventType = 2 // Alias of "FinishConnection"

	// 50 ~ 99 for downstream Connection events
	// Connection established successfully

	EventType_ConnectionStarted EventType = 50
	EventType_TaskStarted       EventType = 50 // Alias of "ConnectionStarted"
	// Connection failed (possibly due to authentication failure)

	EventType_ConnectionFailed EventType = 51
	EventType_TaskFailed       EventType = 51 // Alias of "ConnectionFailed"
	// Connection ended

	EventType_ConnectionFinished EventType = 52
	EventType_TaskFinished       EventType = 52 // Alias of "ConnectionFinished"

	// 100 ~ 149 for upstream Session events

	EventType_StartSession  EventType = 100
	EventType_CancelSession EventType = 101
	EventType_FinishSession EventType = 102

	// 150 ~ 199 for downstream Session events

	EventType_SessionStarted  EventType = 150
	EventType_SessionCanceled EventType = 151
	EventType_SessionFinished EventType = 152
	EventType_SessionFailed   EventType = 153

	// Usage events

	EventType_UsageResponse EventType = 154
	EventType_ChargeData    EventType = 154 // Alias of "UsageResponse"

	// 200 ~ 249 for upstream general events

	EventType_TaskRequest  EventType = 200
	EventType_UpdateConfig EventType = 201

	// 250 ~ 299 for downstream general events

	EventType_AudioMuted EventType = 250

	// 300 ~ 349 for upstream TTS events

	EventType_SayHello EventType = 300

	// 350 ~ 399 for downstream TTS events

	EventType_TTSSentenceStart     EventType = 350
	EventType_TTSSentenceEnd       EventType = 351
	EventType_TTSResponse          EventType = 352
	EventType_TTSEnded             EventType = 359
	EventType_PodcastRoundStart    EventType = 360
	EventType_PodcastRoundResponse EventType = 361
	EventType_PodcastRoundEnd      EventType = 362
	EventType_PodcastEnd           EventType = 363

	// 450 ~ 499 for downstream ASR events

	EventType_ASRInfo     EventType = 450
	EventType_ASRResponse EventType = 451
	EventType_ASREnded    EventType = 459

	// 500 ~ 549 for upstream dialogue events
	// (Ground-Truth-Alignment) text for speech synthesis

	EventType_ChatTTSText EventType = 500

	// 550 ~ 599 for downstream dialogue events

	EventType_ChatResponse EventType = 550
	EventType_ChatEnded    EventType = 559

	// 650 ~ 699 for downstream dialogue events
	// Events for source (original) language subtitle.

	EventType_SourceSubtitleStart    EventType = 650
	EventType_SourceSubtitleResponse EventType = 651
	EventType_SourceSubtitleEnd      EventType = 652
	// Events for target (translation) language subtitle.

	EventType_TranslationSubtitleStart    EventType = 653
	EventType_TranslationSubtitleResponse EventType = 654
	EventType_TranslationSubtitleEnd      EventType = 655
)

var eventTypeNames = map[EventType]string{
	EventType_None:                        "EventType_None",
	EventType_StartConnection:             "EventType_StartConnection",
	EventType_FinishConnection:            "EventType_FinishConnection",
	EventType_ConnectionStarted:           "EventType_ConnectionStarted",
	EventType_ConnectionFailed:            "EventType_ConnectionFailed",
	EventType_ConnectionFinished:          "EventType_ConnectionFinished",
	EventType_StartSession:                "EventType_StartSession",
	EventType_CancelSession:               "EventType_CancelSession",
	EventType_FinishSession:               "EventType_FinishSession",
	EventType_SessionStarted:              "EventType_SessionStarted",
	EventType_SessionCanceled:             "EventType_SessionCanceled",
	EventType_SessionFinished:             "EventType_SessionFinished",
	EventType_SessionFailed:               "EventType_SessionFailed",
	EventType_UsageResponse:               "EventType_UsageResponse",
	EventType_TaskRequest:                 "EventType_TaskRequest",
	EventType_UpdateConfig:                "EventType_UpdateConfig",
	EventType_AudioMuted:                  "EventType_AudioMuted",
	EventType_SayHello:                    "EventType_SayHello",
	EventType_TTSSentenceStart:            "EventType_TTSSentenceStart",
	EventType_TTSSentenceEnd:              "EventType_TTSSentenceEnd",
	EventType_TTSResponse:                 "EventType_TTSResponse",
	EventType_TTSEnded:                    "EventType_TTSEnded",
	EventType_PodcastRoundStart:           "EventType_PodcastRoundStart",
	EventType_PodcastRoundResponse:        "EventType_PodcastRoundResponse",
	EventType_PodcastRoundEnd:             "EventType_PodcastRoundEnd",
	EventType_ASRInfo:                     "EventType_ASRInfo",
	EventType_ASRResponse:                 "EventType_ASRResponse",
	EventType_ASREnded:                    "EventType_ASREnded",
	EventType_ChatTTSText:                 "EventType_ChatTTSText",
	EventType_ChatResponse:                "EventType_ChatResponse",
	EventType_ChatEnded:                   "EventType_ChatEnded",
	EventType_SourceSubtitleStart:         "EventType_SourceSubtitleStart",
	EventType_SourceSubtitleResponse:      "EventType_SourceSubtitleResponse",
	EventType_SourceSubtitleEnd:           "EventType_SourceSubtitleEnd",
	EventType_TranslationSubtitleStart:    "EventType_TranslationSubtitleStart",
	EventType_TranslationSubtitleResponse: "EventType_TranslationSubtitleResponse",
	EventType_TranslationSubtitleEnd:      "EventType_TranslationSubtitleEnd",
}

func (t EventType) String() string {
	if name, ok := eventTypeNames[t]; ok {
		return name
	}
	return fmt.Sprintf("EventType_(%d)", t)
}

// 0                 1                 2                 3
// | 0 1 2 3 4 5 6 7 | 0 1 2 3 4 5 6 7 | 0 1 2 3 4 5 6 7 | 0 1 2 3 4 5 6 7 |
// +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
// |    Version      |   Header Size   |     Msg Type    |      Flags      |
// |   (4 bits)      |    (4 bits)     |     (4 bits)    |     (4 bits)    |
// +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
// | Serialization   |   Compression   |           Reserved                |
// |   (4 bits)      |    (4 bits)     |           (8 bits)                |
// +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
// |                                                                       |
// |                   Optional Header Extensions                          |
// |                     (if Header Size > 1)                              |
// |                                                                       |
// +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
// |                                                                       |
// |                           Payload                                     |
// |                      (variable length)                                |
// |                                                                       |
// +-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+

type Message struct {
	Version       VersionBits
	HeaderSize    HeaderSizeBits
	MsgType       MsgType
	MsgTypeFlag   MsgTypeFlagBits
	Serialization SerializationBits
	Compression   CompressionBits

	EventType EventType
	SessionID string
	ConnectID string
	Sequence  int32
	ErrorCode uint32

	Payload []byte
}

var (
	errDataTooShort        = errors.New("data too short")
	errInsufficientHeader  = errors.New("insufficient header bytes")
	errUnexpectedTrailing  = errors.New("unexpected data after message")
	errUnsupportedMsgType  = errors.New("unsupported message type")
	errSessionIDTooBig     = errors.New("session ID size exceeds max(uint32)")
	errPayloadTooBig       = errors.New("payload size exceeds max(uint32)")
	errUnexpectedWSMsgType = errors.New("unexpected Websocket message type")
	errUnexpectedMsg       = errors.New("unexpected message")
	errReadMsgFailed       = errors.New("读取 websocket 消息失败")
	errWriteMsgFailed      = errors.New("写入 websocket 消息失败")
)

func NewMessageFromBytes(data []byte) (*Message, error) {
	if len(data) < 3 {
		return nil, fmt.Errorf("%w: expected at least 3 bytes, got %d", errDataTooShort, len(data))
	}

	typeAndFlag := data[1]

	msg, err := NewMessage(MsgType(typeAndFlag>>4), MsgTypeFlagBits(typeAndFlag&0b00001111))
	if err != nil {
		return nil, err
	}

	if err := msg.Unmarshal(data); err != nil {
		return nil, err
	}

	return msg, nil
}

func NewMessage(msgType MsgType, flag MsgTypeFlagBits) (*Message, error) {
	return &Message{
		MsgType:       msgType,
		MsgTypeFlag:   flag,
		Version:       Version1,
		HeaderSize:    HeaderSize4,
		Serialization: SerializationJSON,
		Compression:   CompressionNone,
	}, nil
}

func (m *Message) String() string {
	switch m.MsgType {
	case MsgTypeAudioOnlyServer, MsgTypeAudioOnlyClient:
		if m.MsgTypeFlag == MsgTypeFlagPositiveSeq || m.MsgTypeFlag == MsgTypeFlagNegativeSeq {
			return fmt.Sprintf("%s, %s, Sequence: %d, PayloadSize: %d", m.MsgType, m.EventType, m.Sequence, len(m.Payload))
		}
		return fmt.Sprintf("%s, %s, PayloadSize: %d", m.MsgType, m.EventType, len(m.Payload))
	case MsgTypeError:
		return fmt.Sprintf("%s, %s, ErrorCode: %d, Payload: %s", m.MsgType, m.EventType, m.ErrorCode, string(m.Payload))
	default:
		if m.MsgTypeFlag == MsgTypeFlagPositiveSeq || m.MsgTypeFlag == MsgTypeFlagNegativeSeq {
			return fmt.Sprintf("%s, %s, Sequence: %d, Payload: %s",
				m.MsgType, m.EventType, m.Sequence, string(m.Payload))
		}
		return fmt.Sprintf("%s, %s, Payload: %s", m.MsgType, m.EventType, string(m.Payload))
	}
}

func (m *Message) Marshal() ([]byte, error) {
	buf := new(bytes.Buffer)

	header := []uint8{
		uint8(m.Version)<<4 | uint8(m.HeaderSize),
		uint8(m.MsgType)<<4 | uint8(m.MsgTypeFlag),
		uint8(m.Serialization)<<4 | uint8(m.Compression),
	}

	headerSize := 4 * int(m.HeaderSize)
	if padding := headerSize - len(header); padding > 0 {
		header = append(header, make([]uint8, padding)...)
	}

	if err := binary.Write(buf, binary.BigEndian, header); err != nil {
		return nil, fmt.Errorf("序列化消息头失败: %w", err)
	}

	writers, err := m.writers()
	if err != nil {
		return nil, err
	}

	for _, write := range writers {
		if err := write(buf); err != nil {
			return nil, err
		}
	}

	return buf.Bytes(), nil
}

func (m *Message) Unmarshal(data []byte) error {
	buf := bytes.NewBuffer(data)

	versionAndHeaderSize, err := buf.ReadByte()
	if err != nil {
		return fmt.Errorf("读取版本/头部大小字节失败: %w", err)
	}

	m.Version = VersionBits(versionAndHeaderSize >> 4)
	m.HeaderSize = HeaderSizeBits(versionAndHeaderSize & 0b00001111)

	_, err = buf.ReadByte()
	if err != nil {
		return fmt.Errorf("读取消息类型字节失败: %w", err)
	}

	serializationCompression, err := buf.ReadByte()
	if err != nil {
		return fmt.Errorf("读取序列化/压缩字节失败: %w", err)
	}

	m.Serialization = SerializationBits(serializationCompression & 0b11110000)
	m.Compression = CompressionBits(serializationCompression & 0b00001111)

	headerSize := 4 * int(m.HeaderSize)
	readSize := 3
	if paddingSize := headerSize - readSize; paddingSize > 0 {
		if n, err := buf.Read(make([]byte, paddingSize)); err != nil || n < paddingSize {
			return fmt.Errorf("%w: expected %d, got %d", errInsufficientHeader, paddingSize, n)
		}
	}

	readers, err := m.readers()
	if err != nil {
		return err
	}

	for _, read := range readers {
		if err := read(buf); err != nil {
			return err
		}
	}

	if _, err := buf.ReadByte(); err != io.EOF {
		return fmt.Errorf("%w: %w", errUnexpectedTrailing, err)
	}

	return nil
}

func (m *Message) writers() ([]func(*bytes.Buffer) error, error) {
	var writers []func(*bytes.Buffer) error
	if m.MsgTypeFlag == MsgTypeFlagWithEvent {
		writers = append(writers, m.writeEvent, m.writeSessionID)
	}

	switch m.MsgType {
	case MsgTypeFullClientRequest, MsgTypeFullServerResponse, MsgTypeFrontEndResultServer, MsgTypeAudioOnlyClient, MsgTypeAudioOnlyServer:
		if m.MsgTypeFlag == MsgTypeFlagPositiveSeq || m.MsgTypeFlag == MsgTypeFlagNegativeSeq {
			writers = append(writers, m.writeSequence)
		}
	case MsgTypeError:
		writers = append(writers, m.writeErrorCode)
	default:
		return nil, fmt.Errorf("%w: %d", errUnsupportedMsgType, m.MsgType)
	}

	writers = append(writers, m.writePayload)
	return writers, nil
}

func (m *Message) writeEvent(buf *bytes.Buffer) error {
	if err := binary.Write(buf, binary.BigEndian, m.EventType); err != nil {
		return fmt.Errorf("写入事件类型失败: %w", err)
	}
	return nil
}

func (m *Message) writeSessionID(buf *bytes.Buffer) error {
	switch m.EventType {
	case EventType_StartConnection, EventType_FinishConnection,
		EventType_ConnectionStarted, EventType_ConnectionFailed:
		return nil
	}

	size := len(m.SessionID)
	if size > math.MaxUint32 {
		return fmt.Errorf("%w: %d", errSessionIDTooBig, size)
	}

	if err := binary.Write(buf, binary.BigEndian, uint32(size)); err != nil {
		return fmt.Errorf("写入会话 ID 长度失败: %w", err)
	}

	buf.WriteString(m.SessionID)
	return nil
}

func (m *Message) writeSequence(buf *bytes.Buffer) error {
	if err := binary.Write(buf, binary.BigEndian, m.Sequence); err != nil {
		return fmt.Errorf("写入序列号失败: %w", err)
	}
	return nil
}

func (m *Message) writeErrorCode(buf *bytes.Buffer) error {
	if err := binary.Write(buf, binary.BigEndian, m.ErrorCode); err != nil {
		return fmt.Errorf("写入错误码失败: %w", err)
	}
	return nil
}

func (m *Message) writePayload(buf *bytes.Buffer) error {
	size := len(m.Payload)
	if size > math.MaxUint32 {
		return fmt.Errorf("%w: %d", errPayloadTooBig, size)
	}

	if err := binary.Write(buf, binary.BigEndian, uint32(size)); err != nil {
		return fmt.Errorf("写入 payload 长度失败: %w", err)
	}

	buf.Write(m.Payload)
	return nil
}

func (m *Message) readers() ([]func(*bytes.Buffer) error, error) {
	var readers []func(*bytes.Buffer) error
	switch m.MsgType {
	case MsgTypeFullClientRequest, MsgTypeFullServerResponse, MsgTypeFrontEndResultServer, MsgTypeAudioOnlyClient, MsgTypeAudioOnlyServer:
		if m.MsgTypeFlag == MsgTypeFlagPositiveSeq || m.MsgTypeFlag == MsgTypeFlagNegativeSeq {
			readers = append(readers, m.readSequence)
		}
	case MsgTypeError:
		readers = append(readers, m.readErrorCode)
	default:
		return nil, fmt.Errorf("%w: %d", errUnsupportedMsgType, m.MsgType)
	}

	if m.MsgTypeFlag == MsgTypeFlagWithEvent {
		readers = append(readers, m.readEvent, m.readSessionID, m.readConnectID)
	}

	readers = append(readers, m.readPayload)
	return readers, nil
}

func (m *Message) readEvent(buf *bytes.Buffer) error {
	if err := binary.Read(buf, binary.BigEndian, &m.EventType); err != nil {
		return fmt.Errorf("读取事件类型失败: %w", err)
	}
	return nil
}

func (m *Message) readSessionID(buf *bytes.Buffer) error {
	switch m.EventType {
	case EventType_StartConnection, EventType_FinishConnection,
		EventType_ConnectionStarted, EventType_ConnectionFailed,
		EventType_ConnectionFinished:
		return nil
	}

	var size uint32
	if err := binary.Read(buf, binary.BigEndian, &size); err != nil {
		return fmt.Errorf("读取会话 ID 长度失败: %w", err)
	}

	if size > 0 {
		m.SessionID = string(buf.Next(int(size)))
	}

	return nil
}

func (m *Message) readConnectID(buf *bytes.Buffer) error {
	switch m.EventType {
	case EventType_ConnectionStarted, EventType_ConnectionFailed,
		EventType_ConnectionFinished:
	default:
		return nil
	}

	var size uint32
	if err := binary.Read(buf, binary.BigEndian, &size); err != nil {
		return fmt.Errorf("读取连接 ID 长度失败: %w", err)
	}

	if size > 0 {
		m.ConnectID = string(buf.Next(int(size)))
	}

	return nil
}

func (m *Message) readSequence(buf *bytes.Buffer) error {
	if err := binary.Read(buf, binary.BigEndian, &m.Sequence); err != nil {
		return fmt.Errorf("读取序列号失败: %w", err)
	}
	return nil
}

func (m *Message) readErrorCode(buf *bytes.Buffer) error {
	if err := binary.Read(buf, binary.BigEndian, &m.ErrorCode); err != nil {
		return fmt.Errorf("读取错误码失败: %w", err)
	}
	return nil
}

func (m *Message) readPayload(buf *bytes.Buffer) error {
	var size uint32
	if err := binary.Read(buf, binary.BigEndian, &size); err != nil {
		return fmt.Errorf("读取 payload 长度失败: %w", err)
	}

	if size > 0 {
		m.Payload = buf.Next(int(size))
	}

	return nil
}

// GzipCompressData compresses input data using gzip
func GzipCompressData(input []byte) []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	if _, err := w.Write(input); err != nil {
		return nil
	}
	_ = w.Close()
	return b.Bytes()
}

// GzipDecompressData decompresses gzipped input data
func GzipDecompressData(input []byte) []byte {
	b := bytes.NewBuffer(input)
	r, _ := gzip.NewReader(b)
	out, _ := io.ReadAll(r)
	_ = r.Close()
	return out
}

func ReceiveMessage(conn *websocket.Conn) (*Message, error) {
	mt, frame, err := conn.ReadMessage()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errReadMsgFailed, err)
	}
	if mt != websocket.BinaryMessage && mt != websocket.TextMessage {
		return nil, fmt.Errorf("%w: %d", errUnexpectedWSMsgType, mt)
	}
	msg, err := NewMessageFromBytes(frame)
	if err != nil {
		return nil, err
	}
	log.Println("receive: ", msg)
	return msg, nil
}

func WaitForEvent(conn *websocket.Conn, msgType MsgType, eventType EventType) (*Message, error) {
	for {
		msg, err := ReceiveMessage(conn)
		if err != nil {
			return nil, err
		}
		if msg.MsgType != msgType || msg.EventType != eventType {
			return nil, fmt.Errorf("%w: %s", errUnexpectedMsg, msg)
		}
		if msg.MsgType == msgType && msg.EventType == eventType {
			return msg, nil
		}
	}
}

func FullClientRequest(conn *websocket.Conn, payload []byte) error {
	msg, err := NewMessage(MsgTypeFullClientRequest, MsgTypeFlagNoSeq)
	if err != nil {
		return err
	}
	msg.Payload = payload
	log.Println("send: ", msg)
	frame, err := msg.Marshal()
	if err != nil {
		return err
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		return fmt.Errorf("%w: %w", errWriteMsgFailed, err)
	}
	return nil
}

func AudioOnlyClient(conn *websocket.Conn, payload []byte, flag MsgTypeFlagBits) error {
	msg, err := NewMessage(MsgTypeAudioOnlyClient, flag)
	if err != nil {
		return err
	}
	msg.Payload = payload
	log.Println("send: ", msg)
	frame, err := msg.Marshal()
	if err != nil {
		return err
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		return fmt.Errorf("%w: %w", errWriteMsgFailed, err)
	}
	return nil
}

func StartConnection(conn *websocket.Conn) error {
	msg, err := NewMessage(MsgTypeFullClientRequest, MsgTypeFlagWithEvent)
	if err != nil {
		return err
	}
	msg.EventType = EventType_StartConnection
	msg.Payload = []byte("{}")
	log.Println("send: ", msg)
	frame, err := msg.Marshal()
	if err != nil {
		return err
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		return fmt.Errorf("%w: %w", errWriteMsgFailed, err)
	}
	return nil
}

func FinishConnection(conn *websocket.Conn) error {
	msg, err := NewMessage(MsgTypeFullClientRequest, MsgTypeFlagWithEvent)
	if err != nil {
		return err
	}
	msg.EventType = EventType_FinishConnection
	msg.Payload = []byte("{}")
	log.Println("send: ", msg)
	frame, err := msg.Marshal()
	if err != nil {
		return err
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		return fmt.Errorf("%w: %w", errWriteMsgFailed, err)
	}
	return nil
}

func StartSession(conn *websocket.Conn, payload []byte, sessionID string) error {
	msg, err := NewMessage(MsgTypeFullClientRequest, MsgTypeFlagWithEvent)
	if err != nil {
		return err
	}
	msg.EventType = EventType_StartSession
	msg.SessionID = sessionID
	msg.Payload = payload
	log.Println("send: ", msg)
	frame, err := msg.Marshal()
	if err != nil {
		return err
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		return fmt.Errorf("%w: %w", errWriteMsgFailed, err)
	}
	return nil
}

func FinishSession(conn *websocket.Conn, sessionID string) error {
	msg, err := NewMessage(MsgTypeFullClientRequest, MsgTypeFlagWithEvent)
	if err != nil {
		return err
	}
	msg.EventType = EventType_FinishSession
	msg.SessionID = sessionID
	msg.Payload = []byte("{}")
	log.Println("send: ", msg)
	frame, err := msg.Marshal()
	if err != nil {
		return err
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		return fmt.Errorf("%w: %w", errWriteMsgFailed, err)
	}
	return nil
}

func CancelSession(conn *websocket.Conn, sessionID string) error {
	msg, err := NewMessage(MsgTypeFullClientRequest, MsgTypeFlagWithEvent)
	if err != nil {
		return err
	}
	msg.EventType = EventType_CancelSession
	msg.SessionID = sessionID
	msg.Payload = []byte("{}")
	log.Println("send: ", msg)
	frame, err := msg.Marshal()
	if err != nil {
		return err
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		return fmt.Errorf("%w: %w", errWriteMsgFailed, err)
	}
	return nil
}

func TaskRequest(conn *websocket.Conn, payload []byte, sessionID string) error {
	msg, err := NewMessage(MsgTypeFullClientRequest, MsgTypeFlagWithEvent)
	if err != nil {
		return err
	}
	msg.EventType = EventType_TaskRequest
	msg.SessionID = sessionID
	msg.Payload = payload
	log.Println("send: ", msg)
	frame, err := msg.Marshal()
	if err != nil {
		return err
	}
	if err := conn.WriteMessage(websocket.BinaryMessage, frame); err != nil {
		return fmt.Errorf("%w: %w", errWriteMsgFailed, err)
	}
	return nil
}
