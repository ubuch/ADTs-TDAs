import random
from errors import *
from constants import *


class Graph:
    def __init__(self, is_directed=False, initial_vertices=None):
        if initial_vertices is None:
            initial_vertices = []
        self.vertices = set(initial_vertices)

        if len(initial_vertices) != len(self.vertices):
            raise DuplicateVertexError(INITIAL_VERTICES_REPEATED)

        self.edges = {}
        for v in self.vertices:
            self.edges[v] = {}
        self.directed = is_directed

    def add_vertex(self, v):
        if v in self.vertices:
            raise DuplicateVertexError(VERTEX_REPEATED, v)

        self.vertices.add(v)
        self.edges[v] = {}

    def remove_vertex(self, v):
        if v not in self.vertices:
            raise VertexNotFoundError(VERTEX_NOT_FOUND, v)

        self.vertices.remove(v)
        if not self.directed:
            for w in list(self.edges[v].keys()):
                self.edges[w].pop(v)
        else:
            for w in self.vertices:
                if v in self.edges[w]:
                    self.edges[w].pop(v)
        self.edges.pop(v)

    def add_edge(self, v, w, weight=1):
        if v not in self.vertices:
            raise VertexNotFoundError(VERTEX_NOT_FOUND, v)
        if w not in self.vertices:
            raise VertexNotFoundError(VERTEX_NOT_FOUND, w)

        self.edges[v][w] = weight
        if not self.directed:
            self.edges[w][v] = weight

    def remove_edge(self, v, w):
        if v not in self.vertices:
            raise VertexNotFoundError(VERTEX_NOT_FOUND, v)
        if w not in self.vertices:
            raise VertexNotFoundError(VERTEX_NOT_FOUND, w)
        if not self.are_connected(v, w):
            raise EdgeNotFoundError(EDGE_NOT_FOUND, v, w)

        self.edges[v].pop(w)
        if not self.directed:
            self.edges[w].pop(v)

    def are_connected(self, v, w):
        if v not in self.vertices:
            raise VertexNotFoundError(VERTEX_NOT_FOUND, v)
        if w not in self.vertices:
            raise VertexNotFoundError(VERTEX_NOT_FOUND, w)

        return w in self.edges[v]

    def edge_weight(self, v, w):
        if not self.are_connected(v, w):
            raise EdgeNotFoundError(EDGE_NOT_FOUND, v, w)

        return self.edges[v][w]

    def get_vertices(self):
        return list(self.vertices)

    def random_vertex(self):
        return random.choice(list(self.vertices))

    def adjacent(self, v):
        if v not in self.vertices:
            raise VertexNotFoundError(VERTEX_NOT_FOUND, v)

        return list(self.edges[v].keys())

    def __str__(self):
        output = []
        for v in self.vertices:
            adjacents = ", ".join(f"{w}({p})" for w, p in self.edges[v].items())
            output.append(f"{v}: {adjacents}")
        return "\n".join(output)
