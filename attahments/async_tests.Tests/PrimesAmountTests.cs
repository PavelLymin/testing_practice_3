using System;
using System.Collections.Concurrent;
using System.Linq;
using System.Threading;
using System.Threading.Tasks;
using NUnit.Framework;
using async_tests;

namespace async_tests.Tests
{
    [TestFixture]
    public class PrimesAmountTests
    {
        private sealed class TestPrimeService : PrimeService
        {
            private readonly Func<int, bool> _checkFunction;

            public ConcurrentBag<int> CheckedNumbers { get; } = new();

            private int _clearCacheCalls;
            private int _completedChecks;
            private int _completedChecksAtClear;

            public int ClearCacheCalls => Volatile.Read(ref _clearCacheCalls);

            public int CompletedChecksAtClear =>
                Volatile.Read(ref _completedChecksAtClear);

            public TestPrimeService(Func<int, bool> checkFunction)
            {
                _checkFunction = checkFunction;
            }

            public override bool CheckIsPrime(int p)
            {
                CheckedNumbers.Add(p);

                try
                {
                    return _checkFunction(p);
                }
                finally
                {
                    Interlocked.Increment(ref _completedChecks);
                }
            }

            public override void ClearCache()
            {
                Interlocked.Increment(ref _clearCacheCalls);
                Interlocked.Exchange(
                    ref _completedChecksAtClear,
                    Volatile.Read(ref _completedChecks));
            }
        }

        // Проверяет, что метод возвращает числа, которые тестовый PrimeService
        // определил как простые.
        [Test]
        public void CountPrimesAmount_ReturnsOnlyPrimeNumbers()
        {
            // Arrange
            var primesAmount = new PrimesAmount(10);

            var primeService = new TestPrimeService(
                number => number == 2 || number == 3 ||
                          number == 5 || number == 7);

            // Act
            var result = primesAmount.CountPrimesAmount(primeService);

            // Assert
            Assert.That(result, Is.EquivalentTo(new[] { 2, 3, 5, 7 }));
        }

        // Проверяет, что при границе 10 передаются на проверку числа от 2 до 9,
        // причём каждое число проверяется ровно один раз.
        [Test]
        public void CountPrimesAmount_ChecksEveryNumberInRange()
        {
            // Arrange
            const int border = 10;

            var primesAmount = new PrimesAmount(border);
            var primeService = new TestPrimeService(_ => true);

            // Act
            primesAmount.CountPrimesAmount(primeService);

            // Assert
            Assert.That(
                primeService.CheckedNumbers,
                Is.EquivalentTo(Enumerable.Range(2, border - 2)));

            Assert.That(primeService.CheckedNumbers.Count, Is.EqualTo(8));
        }

        // Проверяет, что ClearCache вызывается один раз после завершения
        // всех параллельных проверок.
        [Test]
        public void CountPrimesAmount_ClearsCacheAfterAllChecksAreCompleted()
        {
            // Arrange
            var primesAmount = new PrimesAmount(10);
            var primeService = new TestPrimeService(_ => true);

            // Act
            primesAmount.CountPrimesAmount(primeService);

            // Assert
            Assert.Multiple(() =>
            {
                Assert.That(primeService.ClearCacheCalls, Is.EqualTo(1));

                // К моменту очистки все восемь проверок должны завершиться.
                Assert.That(primeService.CompletedChecksAtClear, Is.EqualTo(8));
            });
        }

        // Проверяет, что метод не возвращается, пока параллельная проверка
        // CheckIsPrime ещё заблокирована.
        [Test]
        public async Task CountPrimesAmount_DoesNotReturnBeforeParallelCheckCompletes()
        {
            using var checkStarted = new ManualResetEventSlim();
            using var allowCheckToFinish = new ManualResetEventSlim();

            var primesAmount = new PrimesAmount(3); // Проверяется только число 2.
            var primeService = new TestPrimeService(_ =>
            {
                checkStarted.Set();
                if (!allowCheckToFinish.Wait(TimeSpan.FromSeconds(10)))
                    throw new TimeoutException("The test did not release the check.");

                return true;
            });

            var countingTask = Task.Run(
                () => primesAmount.CountPrimesAmount(primeService));

            try
            {
                Assert.That(
                    checkStarted.Wait(TimeSpan.FromSeconds(10)),
                    Is.True,
                    "CheckIsPrime should start.");
                Assert.That(
                    countingTask.IsCompleted,
                    Is.False,
                    "CountPrimesAmount must wait for the parallel check to finish.");
            }
            finally
            {
                allowCheckToFinish.Set();
                await countingTask.WaitAsync(TimeSpan.FromSeconds(10));
            }

            var result = await countingTask;
            Assert.Multiple(() =>
            {
                Assert.That(result, Is.EquivalentTo(new[] { 2 }));
                Assert.That(primeService.CompletedChecksAtClear, Is.EqualTo(1));
            });
        }

        // Проверяет границу 1: очередь пуста, PrimeService не вызывается,
        // ClearCache не запускается.
        [Test]
        public void CountPrimesAmount_WhenBorderIsOne_ReturnsEmptyQueue()
        {
            // Arrange
            var primesAmount = new PrimesAmount(1);
            var primeService = new TestPrimeService(_ => true);

            // Act
            var result = primesAmount.CountPrimesAmount(primeService);

            // Assert
            Assert.Multiple(() =>
            {
                Assert.That(result, Is.Empty);
                Assert.That(primeService.CheckedNumbers, Is.Empty);
                Assert.That(primeService.ClearCacheCalls, Is.EqualTo(0));
            });
        }

        // Проверяет, что при исключении из CheckIsPrime очередь очищается,
        // а ClearCache всё равно вызывается.
        [Test]
        public void CountPrimesAmount_WhenCheckThrowsException_ReturnsEmptyQueue()
        {
            // Arrange
            var primesAmount = new PrimesAmount(10);

            var primeService = new TestPrimeService(number =>
            {
                if (number == 5)
                    throw new InvalidOperationException("Test exception");

                return true;
            });

            // Act
            var result = primesAmount.CountPrimesAmount(primeService);

            // Assert
            Assert.Multiple(() =>
            {
                // Согласно текущей реализации при исключении очередь очищается.
                Assert.That(result, Is.Empty);

                // Блок finally должен выполниться и при исключении.
                Assert.That(primeService.ClearCacheCalls, Is.EqualTo(1));
            });
        }

        // Проверяет, что конструктор отклоняет нулевую и отрицательную границы.
        [TestCase(0)]
        [TestCase(-1)]
        public void Constructor_WhenBorderIsNotPositive_ThrowsException(int border)
        {
            Assert.Throws<ArgumentOutOfRangeException>(
                () => new PrimesAmount(border));
        }
    }
}
