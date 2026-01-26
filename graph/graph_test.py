import pytest
from graph import Graph
from errors import *
from constants import *


# --- GRAPH CREATION -------------------------------------------------------


def test_initial_empty_graph():
    g = Graph()
    assert g.get_vertices() == []
    assert len(g.edges) == 0


def test_initial_graph_with_vertices():
    g = Graph(initial_vertices=["A", "B"])
    assert set(g.get_vertices()) == {"A", "B"}
    assert "A" in g.edges and "B" in g.edges


def test_initial_graph_with_duplicates():
    with pytest.raises(DuplicateVertexError):
        Graph(initial_vertices=["A", "A"])


# --- VERTICES ----------------------------------------------------------------


def test_add_vertex_ok():
    g = Graph()
    g.add_vertex("A")
    assert "A" in g.vertices


def test_add_vertex_repeated():
    g = Graph()
    g.add_vertex("A")
    with pytest.raises(DuplicateVertexError):
        g.add_vertex("A")


def test_remove_vertex_ok():
    g = Graph()
    g.add_vertex("A")
    g.remove_vertex("A")
    assert "A" not in g.vertices


def test_remove_vertex_nonexistent():
    g = Graph()
    with pytest.raises(VertexNotFoundError):
        g.remove_vertex("A")


# --- EDGES -----------------------------------------------------------------


def test_add_edge_ok_undirected():
    g = Graph()
    g.add_vertex("A")
    g.add_vertex("B")
    g.add_edge("A", "B", 7)

    assert g.edge_weight("A", "B") == 7
    assert g.edge_weight("B", "A") == 7  # symmetric


def test_add_edge_directed():
    g = Graph(is_directed=True)
    g.add_vertex("A")
    g.add_vertex("B")
    g.add_edge("A", "B", 4)

    assert g.edge_weight("A", "B") == 4
    with pytest.raises(EdgeNotFoundError):
        g.edge_weight("B", "A")


def test_add_edge_nonexistent_vertex():
    g = Graph()
    g.add_vertex("A")
    with pytest.raises(VertexNotFoundError):
        g.add_edge("A", "B")


def test_remove_edge_ok_undirected():
    g = Graph()
    g.add_vertex("A")
    g.add_vertex("B")
    g.add_edge("A", "B")
    g.remove_edge("A", "B")

    assert not g.are_connected("A", "B")
    assert not g.are_connected("B", "A")


def test_remove_edge_nonexistent():
    g = Graph()
    g.add_vertex("A")
    g.add_vertex("B")

    with pytest.raises(EdgeNotFoundError):
        g.remove_edge("A", "B")


# --- ADJACENT --------------------------------------------------------------


def test_adjacent_ok():
    g = Graph()
    g.add_vertex("A")
    g.add_vertex("B")
    g.add_vertex("C")
    g.add_edge("A", "B")
    g.add_edge("A", "C")

    adj = g.adjacent("A")
    assert set(adj) == {"B", "C"}


def test_adjacent_nonexistent_vertex():
    g = Graph()
    with pytest.raises(VertexNotFoundError):
        g.adjacent("X")


# --- ARE_CONNECTED ------------------------------------------------------------


def test_are_connected_ok():
    g = Graph()
    g.add_vertex("A")
    g.add_vertex("B")
    g.add_edge("A", "B")
    assert g.are_connected("A", "B")
    assert g.are_connected("B", "A")


def test_are_connected_nonexistent():
    g = Graph()
    g.add_vertex("A")
    g.add_vertex("B")
    assert not g.are_connected("A", "B")


def test_are_connected_nonexistent_vertex():
    g = Graph()
    g.add_vertex("A")
    with pytest.raises(VertexNotFoundError):
        g.are_connected("A", "X")


# --- RANDOM ------------------------------------------------------------------


def test_random_vertex_returns_existing():
    g = Graph()
    for v in ["A", "B", "C"]:
        g.add_vertex(v)

    for _ in range(20):
        assert g.random_vertex() in {"A", "B", "C"}


# --- REPRESENTATION ----------------------------------------------------------


def test_str_format():
    g = Graph()
    g.add_vertex("A")
    g.add_vertex("B")
    g.add_edge("A", "B", 3)

    s = str(g)
    assert "A" in s
    assert "B" in s
    assert "(3)" in s
