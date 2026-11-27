
using System;
using System.Collections.Generic;

using DataStructures_Common;
using Lists;

namespace Heaps
{
    /// <summary>
    /// Minimum Heap Data Structure.
    /// </summary>
    public class BinaryMinHeap<T> : IMinHeap<T>
        where T : IComparable<T>
    {
        private ArrayList<T> _collection { get; set; }

        private Comparer<T> _heapComparer = Comparer<T>.Default;

        // ------------------------------------------------------------
        // Constructors
        // ------------------------------------------------------------

        public BinaryMinHeap() : this(0, null) { }

        public BinaryMinHeap(Comparer<T> comparer)
            : this(0, comparer) { }

        public BinaryMinHeap(int capacity, Comparer<T> comparer)
        {
            _collection = new ArrayList<T>(capacity);
            _heapComparer = comparer ?? Comparer<T>.Default;
        }

        // ------------------------------------------------------------
        // Build Min Heap
        // ------------------------------------------------------------

        private void _buildMinHeap()
        {
            int lastIndex = _collection.Count - 1;
            int lastNodeWithChildren = (_collection.Count / 2) - 1;

            for (int node = lastNodeWithChildren; node >= 0; node--)
            {
                _minHeapify(node, lastIndex);
            }
        }

        /// <summary>
        /// Restores the minimum heap property for a node.
        /// </summary>
        private void _minHeapify(int nodeIndex, int lastIndex)
        {
            int left = nodeIndex * 2 + 1;
            int right = left + 1;
            int smallest = nodeIndex;

            // Check left child
            if (left <= lastIndex &&
                _heapComparer.Compare(
                    _collection[left],
                    _collection[smallest]) < 0)
            {
                smallest = left;
            }

            // Check right child
            if (right <= lastIndex &&
                _heapComparer.Compare(
                    _collection[right],
                    _collection[smallest]) < 0)
            {
                smallest = right;
            }

            // Swap and continue heapifying
            if (smallest != nodeIndex)
            {
                _collection.Swap(nodeIndex, smallest);
                _minHeapify(smallest, lastIndex);
            }
        }

        // ------------------------------------------------------------
        // Sift Up
        // ------------------------------------------------------------

        private void _siftUp(int index)
        {
            while (index > 0)
            {
                int parent = (index - 1) / 2;

                if (_heapComparer.Compare(
                    _collection[index],
                    _collection[parent]) >= 0)
                {
                    break;
                }

                _collection.Swap(index, parent);
                index = parent;
            }
        }

        // ------------------------------------------------------------
        // Count / IsEmpty
        // ------------------------------------------------------------

        public int Count => _collection.Count;

        public bool IsEmpty => _collection.Count == 0;

        // ------------------------------------------------------------
        // Indexer
        // ------------------------------------------------------------

        public T this[int index]
        {
            get
            {
                if (index < 0 || index >= Count)
                    throw new IndexOutOfRangeException();

                return _collection[index];
            }
            set
            {
                if (index < 0 || index >= Count)
                    throw new IndexOutOfRangeException();

                _collection[index] = value;

                if (index > 0 &&
                    _heapComparer.Compare(
                        _collection[index],
                        _collection[(index - 1) / 2]) < 0)
                {
                    _siftUp(index);
                }
                else
                {
                    _minHeapify(index, Count - 1);
                }
            }
        }

        // ------------------------------------------------------------
        // Initialize
        // ------------------------------------------------------------

        public void Initialize(IList<T> newCollection)
        {
            ArgumentNullException.ThrowIfNull(newCollection);

            _collection = new ArrayList<T>(newCollection.Count);

            for (int i = 0; i < newCollection.Count; i++)
            {
                _collection.Add(newCollection[i]);
            }

            _buildMinHeap();
        }

        // ------------------------------------------------------------
        // Add
        // ------------------------------------------------------------

        public void Add(T heapKey)
        {
            _collection.Add(heapKey);
            _siftUp(Count - 1);
        }

        // ------------------------------------------------------------
        // Peek
        // ------------------------------------------------------------

        public T Peek()
        {
            if (IsEmpty)
                throw new InvalidOperationException("Heap is empty.");

            return _collection[0];
        }

        // ------------------------------------------------------------
        // RemoveMin
        // ------------------------------------------------------------

        public void RemoveMin()
        {
            if (IsEmpty)
                throw new InvalidOperationException("Heap is empty.");

            int last = Count - 1;

            if (last > 0)
                _collection.Swap(0, last);

            _collection.RemoveAt(last);

            if (!IsEmpty)
                _minHeapify(0, Count - 1);
        }

        // ------------------------------------------------------------
        // ExtractMin
        // ------------------------------------------------------------

        public T ExtractMin()
        {
            T min = Peek();
            RemoveMin();
            return min;
        }

        // ------------------------------------------------------------
        // Clear
        // ------------------------------------------------------------

        public void Clear()
        {
            _collection.Clear();
        }

        // ------------------------------------------------------------
        // RebuildHeap
        // ------------------------------------------------------------

        public void RebuildHeap()
        {
            _buildMinHeap();
        }

        // ------------------------------------------------------------
        // ToArray / ToList
        // ------------------------------------------------------------

        public T[] ToArray()
        {
            return _collection.ToArray();
        }

        public List<T> ToList()
        {
            return _collection.ToList();
        }
    }
}
