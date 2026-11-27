using System;
using System.Collections.Generic;
using System.Linq;

using Heaps;
using Moq;
using NUnit.Framework;

namespace UnitTests_for_BMH
{
    
    [TestFixture]
    public class BinaryMaxHeapTests
    {
        // ------------------------------------------------------------------
        // Helpers
        // ------------------------------------------------------------------

        private sealed class MutablePriority : IComparable<MutablePriority>
        {
            public int Priority { get; set; }

            public MutablePriority(int priority)
            {
                Priority = priority;
            }

            public int CompareTo(MutablePriority? other)
            {
                return other is null
                    ? 1
                    : Priority.CompareTo(other.Priority);
            }
        }

        private static BinaryMaxHeap<int> HeapOf(params int[] values)
        {
            var heap = new BinaryMaxHeap<int>();
            heap.Initialize(values);
            return heap;
        }

        // добавлена поддержка
        // если куча использует обратный или другой пользовательский компаратор
        private static bool IsMaxHeap<T>(
            T[] array,
            IComparer<T>? comparer = null)
        {
            comparer ??= Comparer<T>.Default;

            for (int i = 0; i < array.Length; i++)
            {
                int left = 2 * i + 1;
                int right = left + 1;

                if (left < array.Length &&
                    comparer.Compare(array[left], array[i]) > 0)
                {
                    return false;
                }

                if (right < array.Length &&
                    comparer.Compare(array[right], array[i]) > 0)
                {
                    return false;
                }
            }
            return true;
        }

        private static List<int> Drain(BinaryMaxHeap<int> heap)
        {
            var result = new List<int>();
            while (!heap.IsEmpty)
                result.Add(heap.ExtractMax());
            return result;
        }

        private static Mock<Comparer<int>> CreateComparerMock(bool reversed = false)
        {
            var mock = new Mock<Comparer<int>>();
            mock.Setup(c => c.Compare(It.IsAny<int>(), It.IsAny<int>()))
                .Returns((int x, int y) => reversed ? y.CompareTo(x) : x.CompareTo(y));
            return mock;
        }

        // ------------------------------------------------------------------
        // Constructors
        // ------------------------------------------------------------------

        // Проверяет, что конструктор без параметров создаёт пустую кучу
        [Test]
        public void DefaultConstructor_CreatesEmptyHeap()
        {
            var heap = new BinaryMaxHeap<int>();

            Assert.That(heap.Count, Is.EqualTo(0));
            Assert.That(heap.IsEmpty, Is.True);
        }
        
        // Проверяет, что конструктор с переданным компаратором создаёт пустую кучу
        [Test]
        public void ComparerConstructor_CreatesEmptyHeap()
        {
            var heap = new BinaryMaxHeap<int>(Comparer<int>.Default);

            Assert.That(heap.Count, Is.EqualTo(0));
            Assert.That(heap.IsEmpty, Is.True);
        }

        // Проверяет, что куча с положительной начальной ёмкостью создаётся корректно
        // и позволяет добавлять элементы
        [Test]
        public void CapacityConstructor_PositiveCapacity_CreatesEmptyUsableHeap()
        {
            var heap = new BinaryMaxHeap<int>(10, Comparer<int>.Default);

            Assert.That(heap.IsEmpty, Is.True);
            heap.Add(4);
            Assert.That(heap.Peek(), Is.EqualTo(4));
        }

        // Проверяет, что при передаче отрицательной начальной ёмкости
        // выбрасывается исключение ArgumentOutOfRangeException
        [Test]
        public void CapacityConstructor_NegativeCapacity_Throws()
        {
            Assert.Throws<ArgumentOutOfRangeException>(
                () => new BinaryMaxHeap<int>(-1, Comparer<int>.Default));
        }

        // Проверяет, что при передаче null вместо компаратора
        // используется компаратор по умолчанию
        [Test]
        public void Constructor_NullComparer_FallsBackToDefaultComparer()
        {
            var heap = new BinaryMaxHeap<int>(4, null);

            heap.Add(1);
            heap.Add(3);
            heap.Add(2);

            Assert.That(heap.Peek(), Is.EqualTo(3));
        }

        // Проверяет, что пользовательский компаратор определяет порядок элементов
        // и влияет на последовательность их извлечения
        [Test]
        public void Constructor_CustomComparer_DeterminesOrdering()
        {
            var reversed = Comparer<int>.Create(
                (a, b) => b.CompareTo(a));

            var heap = new BinaryMaxHeap<int>(reversed);

            heap.Add(5);
            heap.Add(1);
            heap.Add(9);

            Assert.That(
                IsMaxHeap(heap.ToArray(), reversed),
                Is.True);

            Assert.That(Drain(heap), Is.EqualTo(new[] { 1, 5, 9 }));
        }

        // ------------------------------------------------------------------
        // Count / IsEmpty
        // ------------------------------------------------------------------

        // Проверяет, что Count и IsEmpty правильно изменяются
        // при добавлении и удалении элементов
        [Test]
        public void CountAndIsEmpty_TrackAddsAndRemovals()
        {
            var heap = new BinaryMaxHeap<int>();
            Assert.That(heap.IsEmpty, Is.True);

            heap.Add(1);
            heap.Add(2);
            Assert.That(heap.Count, Is.EqualTo(2));
            Assert.That(heap.IsEmpty, Is.False);

            heap.RemoveMax();
            heap.RemoveMax();
            Assert.That(heap.Count, Is.EqualTo(0));
            Assert.That(heap.IsEmpty, Is.True);
        }

        // ------------------------------------------------------------------
        // Indexer - get
        // ------------------------------------------------------------------

        // Проверяет чтение элементов по допустимым индексам,
        // соответствие первого элемента максимальному значению
        // и сохранение свойства максимальной кучи
        [Test]
        public void IndexerGet_ValidIndexes_ReturnHeapOrderElements()
        {
            var heap = HeapOf(1, 2, 3);

            var elements = heap.ToArray();

            Assert.That(heap.Count, Is.EqualTo(3));
            Assert.That(heap[0], Is.EqualTo(heap.Peek()));

            Assert.That(elements, Is.EquivalentTo(new[] { 1, 2, 3 }));
            Assert.That(IsMaxHeap(elements), Is.True);

            for (int i = 0; i < heap.Count; i++)
            {
                Assert.That(heap[i], Is.EqualTo(elements[i]));
            }
        }

        // Проверяет, что попытка получить элемент из пустой кучи
        // приводит к выбросу IndexOutOfRangeException
        [Test]
        public void IndexerGet_EmptyHeap_Throws()
        {
            var heap = new BinaryMaxHeap<int>();

            Assert.Throws<IndexOutOfRangeException>(() => { var _ = heap[0]; });
        }

        // Проверяет обработку отрицательного индекса при чтении элемента
        [Test]
        public void IndexerGet_NegativeIndex_Throws()
        {
            var heap = HeapOf(1, 2, 3);

            Assert.Throws<IndexOutOfRangeException>(() => { var _ = heap[-1]; });
        }

        // Проверяет обработку индекса, равного количеству элементов кучи
        [Test]
        public void IndexerGet_IndexEqualToCount_Throws()
        {
            var heap = HeapOf(1, 2, 3);

            // Heap's own guard uses '>' so this one is rejected by the inner ArrayList.
            Assert.Throws<IndexOutOfRangeException>(() => { var _ = heap[3]; });
        }

        // Проверяет обработку индекса, превышающего количество элементов кучи
        [Test]
        public void IndexerGet_IndexGreaterThanCount_Throws()
        {
            var heap = HeapOf(1, 2, 3);

            Assert.Throws<IndexOutOfRangeException>(() => { var _ = heap[10]; });
        }

        // ------------------------------------------------------------------
        // Indexer - set
        // ------------------------------------------------------------------

        // Проверяет, что запись элемента по недопустимому индексу
        // приводит к выбросу IndexOutOfRangeException
        [TestCase(-1)]
        [TestCase(3)]
        [TestCase(100)]
        public void IndexerSet_InvalidIndex_Throws(int index)
        {
            var heap = HeapOf(1, 2, 3);

            Assert.Throws<IndexOutOfRangeException>(() => heap[index] = 5);
        }

        // Проверяет, что попытка изменить элемент пустой кучи
        // приводит к выбросу IndexOutOfRangeException
        [Test]
        public void IndexerSet_EmptyHeap_Throws()
        {
            var heap = new BinaryMaxHeap<int>();

            Assert.Throws<IndexOutOfRangeException>(() => heap[0] = 5);
        }

        // слишком простой случай, который не выявляет проблему реализации
        // Проверяет изменение элемента на значение меньше корневого
        // и сохранение свойства максимальной кучи
        [Test]
        public void IndexerSet_ValueSmallerThanRoot_PreservesHeapProperty()
        {
            var heap = HeapOf(10, 5, 3); // [10, 5, 3]

            heap[2] = 4;

            Assert.That(heap[2], Is.EqualTo(4));
            Assert.That(IsMaxHeap(heap.ToArray()), Is.True); // --
            Assert.That(heap.Peek(), Is.EqualTo(10));
        }

        // Проверяет, что при установке значения больше корня
        // новый элемент становится максимальным,
        // а свойство максимальной кучи сохраняется
        [Test]
        public void IndexerSet_ValueGreaterThanRoot_PromotesNewMax()
        {
            var heap = HeapOf(10, 5, 3);

            heap[2] = 20;

            Assert.That(heap.Peek(), Is.EqualTo(20));
            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(heap.ToArray(), Is.EquivalentTo(new[] { 20, 10, 5 }));
        }

        // Проверяет изменение элемента на значение, равное его родителю,
        // и сохранение корректного порядка элементов
        [Test]
        public void IndexerSet_ValueEqualToParent_PreservesHeapProperty()
        {
            var heap = HeapOf(10, 5, 3);

            heap[1] = 10;

            Assert.That(heap.Peek(), Is.EqualTo(10));
            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(heap.ToArray(), Is.EquivalentTo(new[] { 10, 10, 3 }));
        }

        // Проверяет изменение корневого элемента как в сторону уменьшения,
        // так и в сторону увеличения, с последующим восстановлением свойства кучи
        [Test]
        public void IndexerSet_RootIndex_ReplacesRootAndKeepsHeapProperty()
        {
            var heap = HeapOf(10, 5, 3);

            heap[0] = 1;

            Assert.That(heap.Peek(), Is.EqualTo(5));
            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);

            heap[0] = 50;

            Assert.That(heap.Peek(), Is.EqualTo(50));
            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
        }

        // проверяет увеличение значения элемента, который должен подняться выше родителя, но остаться ниже корня
        [Test]
        public void IndexerSet_IncreasesNonRootElement_PreservesHeapProperty()
        {
            var heap = HeapOf(100, 50, 90, 10, 20, 80, 70);

            heap[3] = 85;

            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(heap.Peek(), Is.EqualTo(100));
            Assert.That(heap[1], Is.EqualTo(85));
        }

        // Проверяет уменьшение значения родительского элемента
        // и перемещение его большего потомка вверх для восстановления порядка кучи
        [Test]
        public void IndexerSet_DecreasesParentElement_PreservesHeapProperty()
        {
            var heap = HeapOf(100, 50, 90, 10, 20, 80, 70);

            heap[1] = 5;

            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(heap.Peek(), Is.EqualTo(100));
            Assert.That(heap[1], Is.EqualTo(20));
        }

        // ------------------------------------------------------------------
        // Initialize (heapify)
        // ------------------------------------------------------------------

        // Проверяет, что инициализация пустой кучи пустой коллекцией
        // не вызывает ошибок и оставляет кучу пустой
        [Test]
        public void Initialize_EmptyCollection_OnEmptyHeap_StaysEmpty()
        {
            var heap = new BinaryMaxHeap<int>();

            heap.Initialize(new int[0]);

            Assert.That(heap.IsEmpty, Is.True);
        }

        // Заменил тест учитывая исправленную реализацию
        // Проверяет, что передача пустой коллекции в уже заполненную кучу
        // очищает её прежнее содержимое
        [Test]
        public void Initialize_EmptyCollection_ClearsExistingContents()
        {
            var heap = HeapOf(1, 2, 3);

            heap.Initialize(new List<int>());

            Assert.That(heap.Count, Is.EqualTo(0));
            Assert.That(heap.IsEmpty, Is.True);
            Assert.That(heap.ToArray(), Is.Empty);
        }

        // Проверяет, что передача null в метод Initialize
        // приводит к выбросу ArgumentNullException
        [Test]
        public void Initialize_NullCollection_ThrowsArgumentNullException()
        {
            var heap = HeapOf(1, 2, 3);

            Assert.Throws<ArgumentNullException>(
                () => heap.Initialize(null!));
        }

        // Проверяет, что новая непустая коллекция полностью заменяет
        // прежнее содержимое кучи и из неё строится корректная максимальная куча
        [Test]
        public void Initialize_NonEmptyCollection_OverridesExistingContents()
        {
            var heap = HeapOf(100, 50);

            heap.Initialize(new[] { 1, 2, 3 });

            Assert.That(heap.Count, Is.EqualTo(3));
            Assert.That(heap.Peek(), Is.EqualTo(3));
            Assert.That(heap.ToArray(), Is.Not.Contains(100));
        }

        // Проверяет построение кучи из коллекции, содержащей один элемент
        [Test]
        public void Initialize_SingleElement()
        {
            var heap = HeapOf(42);

            Assert.That(heap.Count, Is.EqualTo(1));
            Assert.That(heap.Peek(), Is.EqualTo(42));
        }

        // Проверяет граничный случай построения кучи из двух элементов,
        // когда левый потомок находится на последнем индексе массива
        [Test]
        public void Initialize_TwoElements_LeftChildIsLastIndex_IsSwappedUp()
        {
            // left == lastIndex: kills a "left < lastIndex" boundary mutation
            Assert.That(HeapOf(1, 2).ToArray(), Is.EqualTo(new[] { 2, 1 }));
        }

        // Проверяет перестроение кучи, когда левый потомок больше корня,
        // а правый потомок меньше корня
        [Test]
        public void Initialize_ThreeElements_LeftIsLargest()
        {
            // only the left child is bigger than the node, right child is not
            Assert.That(HeapOf(1, 5, 2).ToArray(), Is.EqualTo(new[] { 5, 1, 2 }));
        }

        // Проверяет перестроение кучи, когда правый потомок является наибольшим элементом
        [Test]
        public void Initialize_ThreeElements_RightIsLargest()
        {
            // right child > left child > node
            Assert.That(HeapOf(1, 2, 5).ToArray(), Is.EqualTo(new[] { 5, 2, 1 }));
        }

        // Проверяет, что при уже максимальном корне лишние перестановки не требуются
        [Test]
        public void Initialize_ThreeElements_RootAlreadyLargest_NoSwap()
        {
            Assert.That(HeapOf(9, 2, 5).ToArray(), Is.EqualTo(new[] { 9, 2, 5 }));
        }

        // Проверяет построение корректной максимальной кучи из семи элементов,
        // сохранение всех исходных значений и правильный порядок извлечения
        [Test]
        public void Initialize_SevenElements_ProducesValidHeap()
        {
            var values = new[] { 1, 2, 3, 4, 5, 6, 7 };

            var heap = HeapOf(values);

            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(heap.Peek(), Is.EqualTo(7));
            Assert.That(heap.ToArray(), Is.EquivalentTo(values));

            Assert.That(
                Drain(heap),
                Is.EqualTo(values.OrderByDescending(x => x).ToArray()));
        }

        // Проверяет, что метод Initialize принимает коллекции разных реализаций IList<T>
        [Test]
        public void Initialize_AcceptsAnIListOfAnyKind()
        {
            var fromList = new BinaryMaxHeap<int>();
            fromList.Initialize(new List<int> { 3, 9, 1 });

            Assert.That(fromList.Peek(), Is.EqualTo(9));
        }

        // Проверяет, что построение кучи не изменяет исходную коллекцию элементов
        [Test]
        public void Initialize_DoesNotModifySourceCollection()
        {
            var source = new[] { 1, 2, 3, 4, 5, 6, 7 };

            HeapOf(source);

            Assert.That(source, Is.EqualTo(new[] { 1, 2, 3, 4, 5, 6, 7 }));
        }

        // Проверяет корректную обработку повторяющихся элементов
        // и сохранение всех дубликатов в куче
        [Test]
        public void Initialize_WithDuplicates_KeepsAllOfThem()
        {
            var heap = HeapOf(4, 4, 4, 2, 2);

            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(Drain(heap), Is.EqualTo(new[] { 4, 4, 4, 2, 2 }));
        }

        // Проверяет построение кучи на случайных наборах разного размера,
        // сохранение свойства максимальной кучи и сортировку при извлечении элементов
        [TestCase(1)]
        [TestCase(2)]
        [TestCase(3)]
        [TestCase(4)]
        [TestCase(7)]
        [TestCase(8)]
        [TestCase(15)]
        [TestCase(16)]
        [TestCase(50)]
        [TestCase(200)]
        public void Initialize_RandomData_ProducesValidHeapAndSortedDrain(int size)
        {
            var rng = new Random(12345 + size);
            var values = Enumerable.Range(0, size).Select(_ => rng.Next(-100, 100)).ToArray();

            var heap = HeapOf(values);

            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(Drain(heap), Is.EqualTo(values.OrderByDescending(x => x).ToList()));
        }

        // ------------------------------------------------------------------
        // Add
        // ------------------------------------------------------------------

        // Проверяет добавление первого элемента в пустую кучу
        // и помещение его в корень
        [Test]
        public void Add_ToEmptyHeap_BecomesRoot()
        {
            var heap = new BinaryMaxHeap<int>();

            heap.Add(7);

            Assert.That(heap.Count, Is.EqualTo(1));
            Assert.That(heap.Peek(), Is.EqualTo(7));
        }

        // Проверяет добавление элемента меньше текущего максимума
        // без изменения максимального значения
        [Test]
        public void Add_SmallerThanMax_MaxUnchanged()
        {
            var heap = HeapOf(10);

            heap.Add(3);

            Assert.That(heap.Peek(), Is.EqualTo(10));
            Assert.That(heap.Count, Is.EqualTo(2));
        }

        // Проверяет добавление элемента, превышающего текущий максимум,
        // и его перемещение в корень
        [Test]
        public void Add_LargerThanMax_BecomesNewMax()
        {
            var heap = HeapOf(10);

            heap.Add(30);

            Assert.That(heap.Peek(), Is.EqualTo(30));
        }


        // Проверяет добавление возрастающей последовательности чисел,
        // сохранение свойства максимальной кучи и порядок извлечения
        [Test]
        public void Add_AscendingSequence_ProducesValidHeap()
        {
            var heap = new BinaryMaxHeap<int>();

            heap.Add(1);
            heap.Add(2);
            heap.Add(3);

            Assert.That(heap.Count, Is.EqualTo(3));
            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(heap.Peek(), Is.EqualTo(3));
            Assert.That(
                heap.ToArray(),
                Is.EquivalentTo(new[] { 1, 2, 3 }));

            Assert.That(Drain(heap), Is.EqualTo(new[] { 3, 2, 1 }));
        }

        // Проверяет, что при добавлении одинаковых элементов
        // все дубликаты сохраняются и корректно извлекаются
        [Test]
        public void Add_Duplicates_AreAllKept()
        {
            var heap = new BinaryMaxHeap<int>();

            heap.Add(5);
            heap.Add(5);
            heap.Add(5);

            Assert.That(heap.Count, Is.EqualTo(3));
            Assert.That(Drain(heap), Is.EqualTo(new[] { 5, 5, 5 }));
        }

        // Проверяет сохранение свойства максимальной кучи
        // и правильного максимума после последовательного добавления случайных значений
        [Test]
        public void Add_ManyRandomValues_KeepsHeapPropertyAfterEveryInsert()
        {
            var rng = new Random(7);
            var heap = new BinaryMaxHeap<int>();
            var added = new List<int>();

            for (int i = 0; i < 100; i++)
            {
                int value = rng.Next(-50, 50);
                added.Add(value);
                heap.Add(value);

                Assert.That(IsMaxHeap(heap.ToArray()), Is.True, "after inserting " + value);
                Assert.That(heap.Peek(), Is.EqualTo(added.Max()));
            }
        }

        // Проверяет автоматическое увеличение внутренней ёмкости массива
        // при добавлении количества элементов, превышающего начальную ёмкость
        [Test]
        public void Add_ExceedsInitialCapacity_ResizesCorrectly()
        {
            var heap = new BinaryMaxHeap<int>(1, Comparer<int>.Default);

            for (int i = 1; i <= 100; i++)
            {
                heap.Add(i);
            }

            Assert.That(heap.Count, Is.EqualTo(100));
            Assert.That(heap.Peek(), Is.EqualTo(100));
            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);

            Assert.That(
                Drain(heap),
                Is.EqualTo(Enumerable.Range(1, 100).Reverse()));
        }

        // ------------------------------------------------------------------
        // Peek
        // ------------------------------------------------------------------

        // Проверяет, что вызов Peek для пустой кучи
        // приводит к выбросу исключения.
        [Test]
        public void Peek_EmptyHeap_Throws()
        {
            var heap = new BinaryMaxHeap<int>();

            Assert.That(() => heap.Peek(),
                Throws.TypeOf<Exception>().With.Message.EqualTo("Heap is empty."));
        }

        // Проверяет, что Peek возвращает максимальный элемент,
        // не удаляя его из кучи и не изменяя её размер
        [Test]
        public void Peek_ReturnsMaxWithoutRemovingIt()
        {
            var heap = HeapOf(3, 8, 5);

            Assert.That(heap.Peek(), Is.EqualTo(8));
            Assert.That(heap.Peek(), Is.EqualTo(8));
            Assert.That(heap.Count, Is.EqualTo(3));
        }

        // ------------------------------------------------------------------
        // RemoveMax
        // ------------------------------------------------------------------

        // Проверяет, что удаление максимального элемента из пустой кучи
        // приводит к выбросу исключения
        [Test]
        public void RemoveMax_EmptyHeap_Throws()
        {
            var heap = new BinaryMaxHeap<int>();

            Assert.That(() => heap.RemoveMax(),
                Throws.TypeOf<Exception>().With.Message.EqualTo("Heap is empty."));
        }

        // Проверяет удаление единственного элемента
        // и переход кучи в пустое состояние
        [Test]
        public void RemoveMax_SingleElement_LeavesHeapEmpty()
        {
            var heap = HeapOf(1);

            heap.RemoveMax();

            Assert.That(heap.IsEmpty, Is.True);
        }

        // Проверяет удаление максимального элемента из кучи с двумя элементами
        // и сохранение оставшегося элемента
        [Test]
        public void RemoveMax_TwoElements_LeavesTheSmallerOne()
        {
            var heap = HeapOf(1, 2);

            heap.RemoveMax();

            Assert.That(heap.Count, Is.EqualTo(1));
            Assert.That(heap.Peek(), Is.EqualTo(1));
        }

        // Проверяет граничный случай перестроения кучи после удаления корня,
        // когда левый потомок становится последним элементом массива
        [Test]
        public void RemoveMax_ThreeElements_LeftIsLastIndexAfterRemoval_IsSwappedUp()
        {
            // [10, 9, 8] -> swap -> [8, 9, 10] -> remove -> [8, 9]; left == lastIndex, 9 > 8
            var heap = HeapOf(10, 9, 8);

            heap.RemoveMax();

            Assert.That(heap.ToArray(), Is.EqualTo(new[] { 9, 8 }));
        }

        // Проверяет удаление максимального элемента из кучи с семью элементами,
        // сохранение всех остальных элементов и свойства максимальной кучи
        [Test]
        public void RemoveMax_SevenElements_LeavesValidHeap()
        {
            var heap = HeapOf(1, 2, 3, 4, 5, 6, 7);

            heap.RemoveMax();

            Assert.That(heap.Count, Is.EqualTo(6));
            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(heap.Peek(), Is.EqualTo(6));

            Assert.That(
                heap.ToArray(),
                Is.EquivalentTo(new[] { 1, 2, 3, 4, 5, 6 }));

            Assert.That(Drain(heap), Is.EqualTo(new[] { 6, 5, 4, 3, 2, 1 }));
        }

        // Проверяет последовательное удаление всех элементов,
        // переход кучи в пустое состояние и обработку повторного удаления
        [Test]
        public void RemoveMax_Repeatedly_ReturnsToEmptyAndThenThrows()
        {
            var heap = HeapOf(2, 1);

            heap.RemoveMax();
            heap.RemoveMax();

            Assert.That(heap.IsEmpty, Is.True);
            Assert.Throws<Exception>(() => heap.RemoveMax());
        }

        // ------------------------------------------------------------------
        // ExtractMax
        // ------------------------------------------------------------------

        // Проверяет, что попытка извлечь максимальный элемент из пустой кучи
        // приводит к выбросу исключения.
        [Test]
        public void ExtractMax_EmptyHeap_Throws()
        {
            var heap = new BinaryMaxHeap<int>();

            Assert.That(() => heap.ExtractMax(),
                Throws.TypeOf<Exception>().With.Message.EqualTo("Heap is empty."));
        }

        // Проверяет, что ExtractMax возвращает максимальный элемент
        // и одновременно удаляет его из кучи.
        [Test]
        public void ExtractMax_ReturnsMaxAndRemovesIt()
        {
            var heap = HeapOf(4, 9, 2);

            int max = heap.ExtractMax();

            Assert.That(max, Is.EqualTo(9));
            Assert.That(heap.Count, Is.EqualTo(2));
            Assert.That(heap.Peek(), Is.EqualTo(4));
        }

        // Проверяет многократное извлечение максимальных элементов
        // из случайных наборов разного размера в порядке убывания,
        // а также сохранение свойства кучи после каждого извлечения
        [TestCase(1)]
        [TestCase(2)]
        [TestCase(5)]
        [TestCase(33)]
        [TestCase(150)]
        public void ExtractMax_Repeatedly_ReturnsDescendingOrder(int size)
        {
            var rng = new Random(99 + size);
            var values = Enumerable.Range(0, size).Select(_ => rng.Next(0, 1000)).ToArray();
            var heap = HeapOf(values);

            var drained = new List<int>();
            while (!heap.IsEmpty)
            {
                drained.Add(heap.ExtractMax());
                Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            }

            Assert.That(drained, Is.EqualTo(values.OrderByDescending(x => x).ToList()));
        }

        // ------------------------------------------------------------------
        // Clear
        // ------------------------------------------------------------------

        // Проверяет поведение метода Clear при вызове для пустой кучи.
        // Ожидается выброс исключения согласно текущей реализации
        [Test]
        public void Clear_EmptyHeap_Throws()
        {
            var heap = new BinaryMaxHeap<int>();

            Assert.That(() => heap.Clear(),
                Throws.TypeOf<Exception>().With.Message.EqualTo("Heap is empty."));
        }

        // Проверяет удаление всех элементов из непустой кучи
        // и переход кучи в пустое состояние.
        [Test]
        public void Clear_NonEmptyHeap_RemovesEverything()
        {
            var heap = HeapOf(1, 2, 3);

            heap.Clear();

            Assert.That(heap.IsEmpty, Is.True);
            Assert.That(heap.Count, Is.EqualTo(0));
        }

        // Проверяет возможность повторного использования кучи
        // после очистки путём добавления новых элементов.
        [Test]
        public void Clear_HeapIsReusableAfterwards()
        {
            var heap = HeapOf(1, 2, 3);
            heap.Clear();

            heap.Add(8);
            heap.Add(4);

            Assert.That(heap.Count, Is.EqualTo(2));
            Assert.That(heap.Peek(), Is.EqualTo(8));
        }

        // ------------------------------------------------------------------
        // RebuildHeap
        // ------------------------------------------------------------------

        // Проверяет, что вызов RebuildHeap для пустой кучи
        // не приводит к выбросу исключения.
        [Test]
        public void RebuildHeap_EmptyHeap_DoesNotThrow()
        {
            var heap = new BinaryMaxHeap<int>();

            Assert.DoesNotThrow(() => heap.RebuildHeap());
            Assert.That(heap.IsEmpty, Is.True);
        }

        // Проверяет восстановление свойства максимальной кучи
        // после изменения значения объекта, уже находящегося внутри кучи.
        [Test]
        public void RebuildHeap_RestoresHeapPropertyAfterElementChanges()
        {
            var heap = new BinaryMaxHeap<MutablePriority>();

            var root = new MutablePriority(100);
            var left = new MutablePriority(50);
            var right = new MutablePriority(90);

            heap.Initialize(new[] { root, left, right });

            // изменяем приоритет объекта, который уже находится в куче
            left.Priority = 120;

            // проверяем, что свойство кучи действительно нарушено
            Assert.That(IsMaxHeap(heap.ToArray()), Is.False);

            heap.RebuildHeap();

            // проверяем восстановление свойства максимальной кучи
            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(heap.Peek().Priority, Is.EqualTo(120));

            var extracted = new List<int>();

            while (!heap.IsEmpty)
            {
                extracted.Add(heap.ExtractMax().Priority);
            }

            Assert.That(extracted, Is.EqualTo(new[] { 120, 100, 90 }));
        }

        // Проверяет, что перестроение уже корректной кучи
        // сохраняет все её элементы и свойство максимальной кучи
        [Test]
        public void RebuildHeap_OnValidHeap_PreservesElementsAndHeapProperty()
        {
            var heap = HeapOf(1, 2, 3, 4, 5, 6, 7);

            var before = heap.ToArray();

            heap.RebuildHeap();

            Assert.That(IsMaxHeap(heap.ToArray()), Is.True);
            Assert.That(heap.ToArray(), Is.EquivalentTo(before));
        }

        // ------------------------------------------------------------------
        // ToArray / ToList
        // ------------------------------------------------------------------

        // Проверяет, что вызов ToArray для пустой кучи возвращает пустой массив
        [Test]
        public void ToArray_EmptyHeap_ReturnsEmptyArray()
        {
            Assert.That(new BinaryMaxHeap<int>().ToArray(), Is.Empty);
        }

        // Проверяет, что ToArray возвращает все элементы кучи,
        // сохраняя их расположение в соответствии со свойством максимальной кучи
        [Test]
        public void ToArray_ReturnsElementsInHeapOrder()
        {
            var heap = HeapOf(1, 2, 3);

            var array = heap.ToArray();

            Assert.That(array, Is.EquivalentTo(new[] { 1, 2, 3 }));
            Assert.That(IsMaxHeap(array), Is.True);
            Assert.That(array[0], Is.EqualTo(3));
        }

        // Проверяет, что ToArray возвращает независимую копию,
        // изменение которой не затрагивает исходную кучу
        [Test]
        public void ToArray_ReturnsIndependentCopy()
        {
            var heap = HeapOf(1, 2, 3);

            var array = heap.ToArray();
            array[0] = -999;

            Assert.That(heap.Peek(), Is.EqualTo(3));
        }

        // Проверяет, что вызов ToList для пустой кучи возвращает пустой список
        [Test]
        public void ToList_EmptyHeap_ReturnsEmptyList()
        {
            Assert.That(new BinaryMaxHeap<int>().ToList(), Is.Empty);
        }

        // Проверяет, что ToList возвращает все элементы кучи
        // и сохраняет корректный порядок максимальной кучи
        [Test]
        public void ToList_ReturnsElementsInHeapOrder()
        {
            var heap = HeapOf(1, 2, 3);

            var list = heap.ToList();

            Assert.That(list, Is.EquivalentTo(new[] { 1, 2, 3 }));
            Assert.That(IsMaxHeap(list.ToArray()), Is.True);
            Assert.That(list[0], Is.EqualTo(3));
        }

        // Проверяет, что ToList возвращает независимую копию,
        // очистка которой не изменяет исходную кучу
        [Test]
        public void ToList_ReturnsIndependentCopy()
        {
            var heap = HeapOf(1, 2, 3);

            var list = heap.ToList();
            list.Clear();

            Assert.That(heap.Count, Is.EqualTo(3));
        }

        // ------------------------------------------------------------------
        // Union
        // ------------------------------------------------------------------

        // Проверяет, что передача null в качестве первой кучи
        // приводит к выбросу ArgumentNullException
        [Test]
        public void Union_FirstHeapNull_Throws()
        {
            var caller = new BinaryMaxHeap<int>();
            BinaryMaxHeap<int>? first = null;
            var second = HeapOf(1);

            Assert.Throws<ArgumentNullException>(() => caller.Union(ref first, ref second));
        }

        // Проверяет, что передача null в качестве второй кучи
        // приводит к выбросу ArgumentNullException
        [Test]
        public void Union_SecondHeapNull_Throws()
        {
            var caller = new BinaryMaxHeap<int>();
            var first = HeapOf(1);
            BinaryMaxHeap<int>? second = null;

            Assert.Throws<ArgumentNullException>(() => caller.Union(ref first, ref second));
        }

        // Проверяет обработку ситуации, когда обе переданные кучи равны null
        [Test]
        public void Union_BothHeapsNull_Throws()
        {
            var caller = new BinaryMaxHeap<int>();
            BinaryMaxHeap<int>? first = null;
            BinaryMaxHeap<int>? second = null;

            Assert.Throws<ArgumentNullException>(() => caller.Union(ref first, ref second));
        }

        // Проверяет объединение двух непустых куч,
        // сохранение всех элементов и корректность результирующей максимальной кучи
        [Test]
        public void Union_MergesAllElementsIntoNewValidHeap()
        {
            var caller = new BinaryMaxHeap<int>();
            var first = HeapOf(5, 1, 9);
            var second = HeapOf(7, 3);

            var union = caller.Union(ref first, ref second);

            Assert.That(union.Count, Is.EqualTo(5));
            Assert.That(IsMaxHeap(union.ToArray()), Is.True);
            Assert.That(Drain(union), Is.EqualTo(new[] { 9, 7, 5, 3, 1 }));
        }

        // Проверяет, что после успешного объединения обе исходные ссылки обнуляются
        [Test]
        public void Union_SetsBothOriginalReferencesToNull()
        {
            var caller = new BinaryMaxHeap<int>();
            var first = HeapOf(1, 2);
            var second = HeapOf(3, 4);

            caller.Union(ref first, ref second);

            Assert.That(first, Is.Null);
            Assert.That(second, Is.Null);
        }

        // Проверяет объединение пустой первой кучи и непустой второй
        // с сохранением всех элементов второй кучи
        [Test]
        public void Union_FirstEmpty_ReturnsCopyOfSecond()
        {
            var caller = new BinaryMaxHeap<int>();
            var first = new BinaryMaxHeap<int>();
            var second = HeapOf(2, 8, 4);

            var union = caller.Union(ref first, ref second);

            Assert.That(Drain(union), Is.EqualTo(new[] { 8, 4, 2 }));
        }

        // Проверяет объединение непустой первой кучи и пустой второй
        // с сохранением всех элементов первой кучи
        [Test]
        public void Union_SecondEmpty_ReturnsCopyOfFirst()
        {
            var caller = new BinaryMaxHeap<int>();
            var first = HeapOf(2, 8, 4);
            var second = new BinaryMaxHeap<int>();

            var union = caller.Union(ref first, ref second);

            Assert.That(Drain(union), Is.EqualTo(new[] { 8, 4, 2 }));
        }

        // Проверяет объединение двух пустых куч
        // с получением новой пустой кучи
        [Test]
        public void Union_BothEmpty_ReturnsEmptyHeap()
        {
            var caller = new BinaryMaxHeap<int>();
            var first = new BinaryMaxHeap<int>();
            var second = new BinaryMaxHeap<int>();

            var union = caller.Union(ref first, ref second);

            Assert.That(union.IsEmpty, Is.True);
        }

        // Проверяет, что при объединении куч сохраняются все повторяющиеся элементы
        [Test]
        public void Union_KeepsDuplicatesFromBothHeaps()
        {
            var caller = new BinaryMaxHeap<int>();
            var first = HeapOf(4, 4);
            var second = HeapOf(4, 1);

            var union = caller.Union(ref first, ref second);

            Assert.That(Drain(union), Is.EqualTo(new[] { 4, 4, 4, 1 }));
        }

        // Проверяет объединение двух ссылок, указывающих на один объект,
        // и отсутствие повторного добавления его элементов
        [Test]
        public void Union_SameHeapPassedTwice_DoesNotDuplicateElements()
        {
            var caller = new BinaryMaxHeap<int>();

            var sharedHeap = HeapOf(4, 1, 7);

            // обе ссылки могут указывать на один и тот же объект
            BinaryMaxHeap<int>? first = sharedHeap;
            BinaryMaxHeap<int>? second = sharedHeap;

            var union = caller.Union(ref first, ref second);

            Assert.That(
                Drain(union),
                Is.EqualTo(new[] { 7, 4, 1 }));

            // исходные объекты действительно опустошаются
            Assert.That(first, Is.Null);
            Assert.That(second, Is.Null);
            Assert.That(sharedHeap.IsEmpty, Is.True);
        }

        // Проверяет, что результирующая куча использует компаратор первой исходной кучи,
        // даже если вторая куча использует другой компаратор
        [Test]
        public void Union_PreservesFirstHeapComparer()
        {
            var reversed = Comparer<int>.Create(
                (a, b) => b.CompareTo(a));

            var caller = new BinaryMaxHeap<int>();

            // первая куча использует обратный компаратор
            BinaryMaxHeap<int>? first =
                new BinaryMaxHeap<int>(reversed);
            // вторая куча использует стандартный компаратор
            BinaryMaxHeap<int>? second =
                new BinaryMaxHeap<int>(Comparer<int>.Default);

            first.Initialize(new[] { 5, 1 });
            second.Initialize(new[] { 9, 3 });

            // объединяем их
            var union = caller.Union(ref first, ref second);
            // проверяем, что результат использует обратный компаратор первой кучи
            // что все элементы присутствуют и извлекаются в ожидаемом порядке
            Assert.That(
                IsMaxHeap(union.ToArray(), reversed),
                Is.True);

            Assert.That(
                Drain(union),
                Is.EqualTo(new[] { 1, 3, 5, 9 }));
            // проверяем, что исходные ссылки обнулены
            Assert.That(first, Is.Null);
            Assert.That(second, Is.Null);
        }

        // ------------------------------------------------------------------
        // ToMinHeap
        // (assumes BinaryMinHeap<T> exposes Count / Peek() / ExtractMin() through IMinHeap<T>)
        // ------------------------------------------------------------------

        // Проверяет, что преобразование сохраняет количество элементов
        // и помещает минимальный элемент в корень новой кучи.
        [Test]
        public void ToMinHeap_ContainsAllElementsWithMinimumOnTop()
        {
            var heap = HeapOf(5, 1, 9, 3);

            var minHeap = heap.ToMinHeap();

            Assert.That(minHeap.Count, Is.EqualTo(4));
            Assert.That(minHeap.Peek(), Is.EqualTo(1));
        }

        // Проверяет извлечение всех элементов преобразованной минимальной кучи
        // в порядке возрастания
        [Test]
        public void ToMinHeap_ExtractsInAscendingOrder()
        {
            var heap = HeapOf(5, 1, 9, 3, 7);

            var minHeap = heap.ToMinHeap();

            var drained = new List<int>();
            while (minHeap.Count > 0)
                drained.Add(minHeap.ExtractMin());

            Assert.That(drained, Is.EqualTo(new[] { 1, 3, 5, 7, 9 }));
        }

        // Проверяет, что изменение преобразованной минимальной кучи
        // не влияет на исходную максимальную кучу
        [Test]
        public void ToMinHeap_DoesNotAffectOriginalHeap()
        {
            var heap = HeapOf(5, 1, 9);

            var minHeap = heap.ToMinHeap();
            minHeap.ExtractMin();

            Assert.That(heap.Count, Is.EqualTo(3));
            Assert.That(heap.Peek(), Is.EqualTo(9));
        }

        // Проверяет, что преобразование пустой максимальной кучи
        // возвращает пустую минимальную кучу.
        [Test]
        public void ToMinHeap_EmptyHeap_ReturnsEmptyMinHeap()
        {
            var minHeap = new BinaryMaxHeap<int>().ToMinHeap();

            Assert.That(minHeap.Count, Is.EqualTo(0));
        }

        // Проверяет сохранение пользовательского обратного компаратора
        // при преобразовании максимальной кучи в минимальную
        [Test]
        public void ToMinHeap_WithReversedComparer_UsesSameOrdering()
        {
            var reversed = Comparer<int>.Create(
                (a, b) => b.CompareTo(a));

            var heap = new BinaryMaxHeap<int>(reversed);
            heap.Initialize(new[] { 4, 8, 2, 6 });

            var minHeap = heap.ToMinHeap();
            // число 8 является минимальным относительно обратного компаратора
            Assert.That(minHeap.Peek(), Is.EqualTo(8));
        }

        // ------------------------------------------------------------------
        // Moq: verifying interaction with the injected comparer
        // ------------------------------------------------------------------

        // Проверяет, что при добавлении первого элемента в пустую кучу
        // вызов компаратора не требуется
        [Test]
        public void Add_SingleElement_NeverInvokesComparer()
        {
            var comparer = CreateComparerMock();
            var heap = new BinaryMaxHeap<int>(comparer.Object);

            heap.Add(1); // IsEmpty branch: no rebuild, so no comparisons

            comparer.Verify(c => c.Compare(It.IsAny<int>(), It.IsAny<int>()), Times.Never());
        }

        // Проверяет, что при добавлении второго элемента
        // куча использует переданный ей компаратор для сравнения значений.
        [Test]
        public void Add_SecondElement_InvokesInjectedComparer()
        {
            var comparer = CreateComparerMock();
            var heap = new BinaryMaxHeap<int>(comparer.Object);

            heap.Add(1);
            heap.Add(2); // non-empty branch: rebuild compares elements

            comparer.Verify(c => c.Compare(It.IsAny<int>(), It.IsAny<int>()), Times.AtLeastOnce());
            Assert.That(heap.Peek(), Is.EqualTo(2));
        }

        // Проверяет, что при построении кучи из коллекции
        // используется переданный пользовательский компаратор
        [Test]
        public void Initialize_InvokesInjectedComparer()
        {
            var comparer = CreateComparerMock();
            var heap = new BinaryMaxHeap<int>(3, comparer.Object);

            heap.Initialize(new[] { 1, 2, 3 });

            comparer.Verify(c => c.Compare(It.IsAny<int>(), It.IsAny<int>()), Times.AtLeastOnce());
            Assert.That(heap.Peek(), Is.EqualTo(3));
        }

        // Проверяет, что компаратор с обратным порядком сравнения
        // позволяет извлекать элементы в порядке возрастания
        [Test]
        public void ReversedComparerMock_TurnsHeapIntoMinFirstHeap()
        {
            var comparer = CreateComparerMock(reversed: true);
            var heap = new BinaryMaxHeap<int>(comparer.Object);

            foreach (var v in new[] { 4, 8, 2, 6 })
                heap.Add(v);

            Assert.That(Drain(heap), Is.EqualTo(new[] { 2, 4, 6, 8 }));
        }

        // Проверяет, что при преобразовании в минимальную кучу
        // используется тот же переданный компаратор
        [Test]
        public void ToMinHeap_PassesTheSameComparerToTheMinHeap()
        {
            var comparer = CreateComparerMock();
            var heap = new BinaryMaxHeap<int>(3, comparer.Object);
            heap.Initialize(new[] { 3, 1, 2 });
            comparer.Invocations.Clear();

            var minHeap = heap.ToMinHeap();

            // The min-heap was built through the injected comparer.
            comparer.Verify(c => c.Compare(It.IsAny<int>(), It.IsAny<int>()), Times.AtLeastOnce());
            Assert.That(minHeap.Peek(), Is.EqualTo(1));
        }
    }
}
