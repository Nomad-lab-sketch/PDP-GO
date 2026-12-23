package basics

// В GO область видимости определяется лексически (на этапе компиляции) и делиться на 2 уровня:
//
// Блочная и пакетная область видимости
//
// Блочная

// func main() {
//     x := 1          // виден до конца функции main
//     {
//         y := 2      // виден только внутри этого блока
//         fmt.Println(x, y)
//     }
//     // fmt.Println(y) // ошибка: y не определён
// }
//
// Пакетная

var (
	Exported = 1 // виден из других пакетов
	internal = 2 // только внутри пакета foo
)

// Затянение в if с инитом
// var err error
// if err := doSomething(); err != nil { // новый err, затеняет внешний
// ...
// }
// внешний err остался nil!

// x := 1
// if true {
//     x := 2   // затенение
//     _ = x
// }
// fmt.Println(x) // 1

// Инструменты для обнаружения затенения
// go vet -shadow (в стандартном vet проверка shadow удалена, но доступна через golang.org/x/tools/go/analysis/passes/shadow).
//
// shadow от golang.org/x/tools:
//
// bash
// go install golang.org/x/tools/go/analysis/passes/shadow/cmd/shadow@latest
// shadow ./...
// staticcheck — проверка SA4006 и др.
