// Package logger содержит асинхронный журнал бизнес-событий блога.
package logger

// EventLogger буферизует события в канале емкостью 100 и обрабатывает их
// одним worker-ом: после задержки формирует timestamp-строку, выводит ее в
// консоль и дописывает в файл. Путь по умолчанию — ./logs/events.log.
type EventLogger struct {
	// TODO: Добавить поля по шагам (импорты os, sync):
	// 1. Добавьте канал событий с буфером 100 и done для уведомления о завершении.
	// 2. Добавьте *os.File, sync.RWMutex и stopped для владения файлом и
	//    синхронизации LogEvent/Stop.
	// 3. Добавьте отдельные sync.Once для одноразового Start и Stop.
	//   eventsChan chan string   // make(chan string, 100)
	//   done       chan struct{} // закрывается worker-ом после drain и Close файла
	//   file       *os.File
	//   mu         sync.RWMutex
	//   stopped    bool
	//   startOnce  sync.Once
	//   stopOnce   sync.Once
	//
	// Один worker владеет file и закрывает его. mu защищает stopped и отправку
	// в закрываемый eventsChan: LogEvent держит RLock до конца send, а Stop
	// получает эксклюзивный Lock перед close(eventsChan). sync.Once делает Start
	// и Stop безопасными при повторном вызове. Жизненный цикл: сначала Start,
	// затем запросы, после HTTP Shutdown — Stop.
}

// TODO: Реализовать NewEventLogger (импорты fmt, os, path/filepath и sync):
//
//  1. Если filePath пуст, используйте ./logs/events.log.
//
//  2. Создайте родительский каталог; при ошибке верните nil и обернутую ошибку.
//
//  3. Откройте файл с CREATE|APPEND|WRONLY, не удаляя прежние записи.
//
//  4. Создайте каналы/синхронизацию и верните EventLogger с открытым файлом.
//
//  5. Если открыть файл не удалось, не возвращайте частично созданный logger:
//     приложение обязано остановить startup.
//
//     dir := filepath.Dir(filePath)
//     if err := os.MkdirAll(dir, 0755); err != nil {
//     return nil, fmt.Errorf("create event log directory: %w", err)
//     }
//     f, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
//     if err != nil {
//     return nil, fmt.Errorf("open event log: %w", err)
//     }
//
// Верните &EventLogger с f, make(chan string, 100) и make(chan struct{}).
// При ошибке не возвращайте частично созданный logger. Не очищайте файл:
// новые события добавляются в конец, старые записи сохраняются.
func NewEventLogger(filePath string) (*EventLogger, error) {
	// TODO: реализовать
	return nil, nil
}

// TODO: Реализовать LogEvent как неблокирующий прием события после успешной записи:
//  1. Возьмите RLock; если stopped=true, снимите lock и завершите вызов.
//  2. Попробуйте отправить event в eventsChan через select с default.
//  3. В каждой ветке снимите RLock; при полной очереди напечатайте предупреждение
//     без содержимого события, не задерживая HTTP-handler.
//
// Пример проверки остановки:
//
//	el.mu.RLock()
//	if el.stopped {
//	    el.mu.RUnlock()
//	    return
//	}
//
// Затем выполните select с отправкой в eventsChan и default. Пример:
//
//	select {
//	case el.eventsChan <- event:
//	    el.mu.RUnlock()
//	default:
//	    el.mu.RUnlock()
//	    fmt.Fprintln(os.Stderr, "event logger: queue full; dropping event")
//	}
//
// RLock удерживается до завершения select, чтобы Stop не закрыл канал между
// проверкой stopped и отправкой. Не логируйте содержимое event.
func (el *EventLogger) LogEvent(event string) {
	// События формируйте в handler только после успешного сохранения:
	// "user <userID> created post <postID>" или
	// "user <userID> created comment <commentID>".
	// TODO: реализовать по алгоритму выше.
}

// TODO: Реализовать Start:
//  1. Используйте startOnce.Do, чтобы повторный вызов не создавал worker повторно.
//  2. Внутри Do запустите go el.worker().
//  3. Вызовите Start до ListenAndServe; Stop предполагает, что worker уже запущен,
//     иначе ожидание done не завершится.
//
// Ожидаемый результат — один worker на весь жизненный цикл приложения.
func (el *EventLogger) Start() {
	// TODO: реализовать по примеру выше.
}

// TODO: Реализовать worker (импорты fmt, os и time):
//
//  1. Читайте eventsChan циклом range: закрытие канала означает, что новых
//     событий не будет, но буфер нужно полностью обработать.
//
//  2. Для каждого события подождите одну секунду и сформируйте строку времени
//     форматом 2006-01-02 15:04:05 и шаблоном из README.
//
//  3. Выведите одну и ту же строку в консоль и файл; проверяйте ошибки записи.
//
//  4. После drain закройте файл, сообщите ошибку Close и только затем закройте
//     done, чтобы Stop дождался закрытия файла.
//
//     for event := range el.eventsChan {
//     time.Sleep(time.Second)
//     line := fmt.Sprintf("[%s] %s",
//     time.Now().Format("2006-01-02 15:04:05"), event)
//     fmt.Println(line)
//     if _, err := fmt.Fprintln(el.file, line); err != nil {
//     fmt.Fprintf(os.Stderr, "event logger: write: %v\n", err)
//     }
//     }
//
// fmt.Println не добавляет второго timestamp-префикса. Ошибка одной записи не
// должна прервать drain: сообщите ее и продолжайте обработку очереди.
func (el *EventLogger) worker() {
	// TODO: реализовать
}

// TODO: Реализовать Stop:
//  1. Используйте stopOnce, чтобы конкурентные/повторные вызовы закрывали канал
//     и ждали worker только один раз.
//  2. Под mu.Lock установите stopped=true и закройте eventsChan; сначала дождитесь
//     освобождения RLock всеми текущими LogEvent, чтобы не было send в closed channel.
//  3. Снимите lock и дождитесь <-done; worker к этому моменту должен обработать
//     очередь и закрыть файл.
//  4. Вызывайте Stop только после Server.Shutdown; при остановке до этого новые
//     HTTP-запросы могут попытаться отправить событие.
//
// Скелет критической секции:
//
//	el.mu.Lock()
//	el.stopped = true
//	close(el.eventsChan)
//	el.mu.Unlock()
//	<-el.done
//
// Не вызывайте log.Fatal до Stop: он завершает процесс и не дает корректно
// освободить ресурсы.
func (el *EventLogger) Stop() {
	// TODO: реализовать по алгоритму выше.
}
