package logging

import (
	"context"
	reqid "github.com/flastors/gw-exchanger/pkg/utils/request_id"
	"io"
	"log/slog"
	"os"
	"strings"
)

// Logger - наша обертка над slog.Logger
type Logger struct {
	inner *slog.Logger
	file  *os.File
}

// New создает новый инстанс логгера.
// levelStr: строка уровня (debug, info, warn, error). Берется из env.
// filePath: путь к файлу логов. Если пустой, пишется только в stdout.
func New(levelStr, filePath string) (*Logger, error) {
	// 1. Обработка уровня логирования
	var level slog.Level
	if levelStr == "" {
		levelStr = "info" // Уровень по умолчанию
	}
	// slog.Level умеет парсить строки "info", "debug" и т.д.
	if err := level.UnmarshalText([]byte(strings.ToLower(levelStr))); err != nil {
		level = slog.LevelInfo
	}

	// 2. Настройка вывода (Файл + Терминал)
	var writers []io.Writer
	writers = append(writers, os.Stdout) // Всегда пишем в терминал

	var file *os.File
	if filePath != "" {
		// Открываем файл в режиме добавления (Append), создаем если нет
		f, err := os.OpenFile(filePath, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		if err != nil {
			return nil, err
		}
		writers = append(writers, f)
		file = f
	}

	// Объединяем потоки вывода
	multiWriter := io.MultiWriter(writers...)

	// 3. Создание обработчика (Handler)
	// Используем JSON формат, так как он лучше подходит для файлов и парсинга,
	// но в терминале тоже читаем. Можно заменить на NewTextHandler для красивого текста.
	opts := &slog.HandlerOptions{
		Level: level,
		// Добавляем уровень в атрибуты явно, если нужно (в JSON он и так есть)
	}
	handler := slog.NewJSONHandler(multiWriter, opts)

	return &Logger{
		inner: slog.New(handler),
		file:  file,
	}, nil
}

// Close закрывает файл логов (важно вызывать при завершении приложения)
func (l *Logger) Close() error {
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// Info логирует информационное сообщение.
// args передаются парами: "key", value, "key2", value2...
func (l *Logger) Info(ctx context.Context, msg string, args ...any) {
	l.inner.InfoContext(ctx, msg, args...)
}

// Warn логирует предупреждение.
func (l *Logger) Warn(ctx context.Context, msg string, args ...any) {
	l.inner.WarnContext(ctx, msg, args...)
}

// Error логирует ошибку.
// err передается отдельно для стандартной обработки стека/сообщения.
func (l *Logger) Error(ctx context.Context, msg string, err error, args ...any) {
	// Добавляем ошибку как атрибут "error"
	allArgs := append(args, slog.Any("error", err))
	l.inner.ErrorContext(ctx, msg, allArgs...)
}

// Debug логирует отладочное сообщение.
func (l *Logger) Debug(ctx context.Context, msg string, args ...any) {
	l.inner.DebugContext(ctx, msg, args...)
}

// With создает дочерний логгер с добавленными полями (контекст логирования).
func (l *Logger) With(args ...any) *Logger {
	return &Logger{
		inner: l.inner.With(args...),
		file:  l.file, // Файл разделяем, закрывать его нужно через оригинальный инстанс
	}
}

// InfoWithReqID — удобная обертка, которая автоматически добавляет request_id из контекста
func (l *Logger) InfoWithReqID(ctx context.Context, msg string, args ...any) {
	if reqID := reqid.FromContext(ctx); reqID != "" {
		args = append([]any{"request_id", reqID}, args...)
	}
	l.Info(ctx, msg, args...)
}

func (l *Logger) DebugWithReqID(ctx context.Context, msg string, args ...any) {
	if reqID := reqid.FromContext(ctx); reqID != "" {
		args = append([]any{"request_id", reqID}, args...)
	}
	l.Debug(ctx, msg, args...)
}

// ErrorWithReqID — аналогично для ошибок
func (l *Logger) ErrorWithReqID(ctx context.Context, msg string, err error, args ...any) {
	if reqID := reqid.FromContext(ctx); reqID != "" {
		args = append([]any{"request_id", reqID}, args...)
	}
	l.Error(ctx, msg, err, args...)
}
