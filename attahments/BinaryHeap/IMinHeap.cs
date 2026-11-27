
using System;
using System.Collections.Generic;

namespace Heaps
{
    /// <summary>
    /// Interface for a Minimum Heap.
    /// </summary>
    public interface IMinHeap<T> where T : IComparable<T>
    {
        int Count { get; }

        bool IsEmpty { get; }

        T this[int index] { get; set; }

        void Initialize(IList<T> newCollection);

        void Add(T heapKey);

        T Peek();

        void RemoveMin();

        T ExtractMin();

        void Clear();

        void RebuildHeap();

        T[] ToArray();

        List<T> ToList();
    }
}
