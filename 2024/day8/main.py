import pathlib

current_dir = pathlib.Path(__file__).parent.resolve()
input_data_path = current_dir.joinpath("input.txt")

with open(input_data_path, "r") as input_file:
    data = input_file.readlines()


test_cases_pt1 = [
    (
        [
            "..........",
            "..........",
            "..........",
            "....a.....",
            "..........",
            ".....a....",
            "..........",
            "..........",
            "..........",
            "..........",
        ],
        [
            "..........",
            "...#......",
            "..........",
            "....a.....",
            "..........",
            ".....a....",
            "..........",
            "......#...",
            "..........",
            "..........",
        ],
        2,
    ),
    (
        [
            "..........",
            "..........",
            "..........",
            "....a.....",
            "........a.",
            ".....a....",
            "..........",
            "..........",
            "..........",
            "..........",
        ],
        [
            "..........",
            "...#......",
            "#.........",
            "....a.....",
            "........a.",
            ".....a....",
            "..#.......",
            "......#...",
            "..........",
            "..........",
        ],
        4,
    ),
    (
        [
            "............",
            "........0...",
            ".....0......",
            ".......0....",
            "....0.......",
            "......A.....",
            "............",
            "............",
            "........A...",
            ".........A..",
            "............",
            "............",
        ],
        [
            "......#....#",
            "...#....0...",
            "....#0....#.",
            "..#....0....",
            "....0....#..",
            ".#....A.....",
            "...#........",
            "#......#....",
            "........A...",
            ".........A..",
            "..........#.",
            "..........#.",
        ],
        14,
    ),
]

test_cases_pt2 = [
    (
        [
            "T.........",
            "...T......",
            ".T........",
            "..........",
            "..........",
            "..........",
            "..........",
            "..........",
            "..........",
            "..........",
        ],
        [
            "T....#....",
            "...T......",
            ".T....#...",
            ".........#",
            "..#.......",
            "..........",
            "...#......",
            "..........",
            "....#.....",
            "..........",
        ],
        9,
    ),
    (
        [
            "............",
            "........0...",
            ".....0......",
            ".......0....",
            "....0.......",
            "......A.....",
            "............",
            "............",
            "........A...",
            ".........A..",
            "............",
            "............",
        ],
        [
            "##....#....#",
            ".#.#....0...",
            "..#.#0....#.",
            "..##...0....",
            "....0....#..",
            ".#...#A....#",
            "...#..#.....",
            "#....#.#....",
            "..#.....A...",
            "....#....A..",
            ".#........#.",
            "...#......##",
        ],
        34,
    ),
    (
        [
            "D....",
            ".....",
            "..D..",
            ".....",
            ".....",
        ],
        [
            "D....",
            ".....",
            "..D..",
            ".....",
            "....#",
        ],
        2,
    ),
]


def setup_test_cases(test_cases):
    _test_cases = []
    for data, result, num_antinodes in test_cases:
        _data = [list(r) for r in data]
        _result = [list(r) for r in result]
        _test_cases.append((_data, _result, num_antinodes))
    test_cases = _test_cases

    return test_cases


def _get_antenna_positions(data) -> dict[chr, list[tuple[chr, int, int]]]:
    antenna_positions = {}
    for i, row in enumerate(data):
        for j, cell in enumerate(row):
            if cell.isalnum():
                if cell not in antenna_positions:
                    antenna_positions[cell] = []
                antenna_positions[cell].append((i, j))
    return antenna_positions


def _get_antenna_pairs(
    antenna_positions,
) -> list[tuple[chr, tuple[int, int], tuple[int, int]]]:
    antenna_position_pairs = []
    for antenna, positions in antenna_positions.items():
        positions = list(positions)
        for i in range(len(positions)):
            for j in range(i + 1, len(positions)):
                antenna_position_pairs.append((antenna, positions[i], positions[j]))
    return antenna_position_pairs


def _get_antinode_positions(
    antenna_position_pairs, harmonics
) -> dict[chr, list[tuple[int, int]]]:

    def _get_points_info_and_distance(p1, p2):
        dx = p2[0] - p1[0]
        dy = p2[1] - p1[1]
        return dx, dy

    antinode_positions = {}
    for antenna, p1, p2 in antenna_position_pairs:
        if antenna not in antinode_positions:
            antinode_positions[antenna] = []
        dx, dy = _get_points_info_and_distance(p1, p2)

        if not harmonics:
            antinode1 = (p1[0] - dx, p1[1] - dy)
            antinode2 = (p2[0] + dx, p2[1] + dy)
            antinode_positions[antenna].append(antinode1)
            antinode_positions[antenna].append(antinode2)
        else:
            for i in range(1, harmonics + 1):
                antinode1 = (p1[0] - dx * i, p1[1] - dy * i)
                antinode2 = (p2[0] + dx * i, p2[1] + dy * i)
                antinode_positions[antenna].append(antinode1)
                antinode_positions[antenna].append(antinode2)

    return antinode_positions


def _filter_antinode_positions_within_map(
    antinode_positions, max_x, max_y
) -> dict[chr, list[tuple[int, int]]]:

    def point_is_within_bounds(point, max_x, max_y):
        return 0 <= point[0] < max_x and 0 <= point[1] < max_y

    filtered_antinode_positions = {}
    for antenna, antinodes in antinode_positions.items():
        if antenna not in filtered_antinode_positions:
            filtered_antinode_positions[antenna] = []
        for antinode in antinodes:
            if point_is_within_bounds(antinode, max_x, max_y):
                filtered_antinode_positions[antenna].append(antinode)
    return filtered_antinode_positions


def get_antinode_positions_within_map(data, harmonics: int = 0):
    antenna_positions: dict[chr, list[tuple[int, int]]] = _get_antenna_positions(data)
    antenna_position_pairs: list[tuple[chr, tuple[int, int], tuple[int, int]]] = (
        _get_antenna_pairs(antenna_positions)
    )
    antinode_positions: dict[chr, list[tuple[int, int]]] = _get_antinode_positions(
        antenna_position_pairs, harmonics
    )
    max_x, max_y = len(data), len(data[0])
    antinode_positions: dict[chr, list[tuple[int, int]]] = (
        _filter_antinode_positions_within_map(antinode_positions, max_x, max_y)
    )
    return antinode_positions


def test_get_antinode_positions_within_map():
    data, soln, num_antinodes = test_cases_pt2[0]
    harmonics = len(data) + len(data[0])

    antenna_positions: dict[chr, list[tuple[int, int]]] = _get_antenna_positions(data)
    print("antenna_positions")
    print(antenna_positions)
    antenna_position_pairs: list[tuple[chr, tuple[int, int], tuple[int, int]]] = (
        _get_antenna_pairs(antenna_positions)
    )
    print("antenna_position_pairs")
    print(antenna_position_pairs)
    antinode_positions: dict[chr, list[tuple[int, int]]] = _get_antinode_positions(
        antenna_position_pairs, harmonics
    )
    max_x, max_y = len(data), len(data[0])
    antinode_positions: dict[chr, list[tuple[int, int]]] = (
        _filter_antinode_positions_within_map(antinode_positions, max_x, max_y)
    )
    print("antinode_positions")
    print(antinode_positions)
    return antinode_positions


def _convert_antinode_positions_to_map(antinode_positions, data):
    for antenna, antinodes in antinode_positions.items():
        for antinode in antinodes:
            if data[antinode[0]][antinode[1]] == ".":
                data[antinode[0]][antinode[1]] = "#"
    return data


def run_tests(test_cases, harmonics=0):
    print("Running tests")
    for data, solution, num_antinodes in test_cases:
        antinode_positions = get_antinode_positions_within_map(data, harmonics)
        result = _convert_antinode_positions_to_map(antinode_positions, data)
        success = True
        print(
            "solution",
            " " * (len(solution[0]) // 2 + (len(solution[0]) - len("solution"))),
            "result",
        )
        for row1, row2 in zip(solution, result):
            success = success and (row1 == row2)
            print("".join(row1), " " * (len(row1) // 2), "".join(row2))
        antinode_set = set()
        for antinodes in antinode_positions.values():
            antinode_set.update(antinodes)
        print(
            f"num antinodes -- result: {len(antinode_set)}, expected: {num_antinodes}"
        )
        print()
        print(success and (len(antinode_set) == num_antinodes))
        print()


if __name__ == "__main__":
    test_cases = setup_test_cases(test_cases_pt1)
    run_tests(test_cases)

    data = [list(r.strip()) for r in data]

    antinode_positions = get_antinode_positions_within_map(data)

    antinode_set = set()
    for antinodes in antinode_positions.values():
        antinode_set.update(antinodes)
    print(f"Total unique antinodes: {len(antinode_set)}")
    print()

    test_cases = setup_test_cases(test_cases_pt2)
    harmonics = max(map(lambda x: len(x[0]) + len(x[0][0]), test_cases))
    run_tests(test_cases, harmonics=harmonics)

    antinode_positions = get_antinode_positions_within_map(
        data, harmonics=len(data) + len(data[0])
    )

    antinode_set = set()
    for antinodes in antinode_positions.values():
        antinode_set.update(antinodes)
    print(f"Total unique antinodes with harmonics: {len(antinode_set)}")
    print()

    print("=" * 20)
    print("=" * 20)

    print()

    test_get_antinode_positions_within_map()
