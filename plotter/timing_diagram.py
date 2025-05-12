import json
import os
import argparse
import matplotlib.pyplot as plt
from glob import glob


def load_json(file_path):
    with open(file_path, 'r') as file:
        return json.load(file)


def generate_timeline(json_file, output_dir, slice_width):
    data = load_json(json_file)
    number_of_tasks = len(data)

    tasks = []
    y_positions = []
    graph_length = 0
    min_time = float("inf")

    for i, task_name in enumerate(data):
        y = number_of_tasks - i
        tasks.append(task_name)
        y_positions.append(y)

        info = data[task_name]
        for start, duration in info["executions"]:
            graph_length = max(graph_length, start + duration)
            min_time = min(min_time, start)
        for t in info["arrivals"] or []:
            min_time = min(min_time, t)

    num_slices = int((graph_length - min_time + slice_width - 1) // slice_width)
    base_name = os.path.splitext(os.path.basename(json_file))[0]
    output_subdir = os.path.join(output_dir, base_name)
    os.makedirs(output_subdir, exist_ok=True)

    for slice_index in range(num_slices):
        slice_start = min_time + slice_index * slice_width
        slice_end = slice_start + slice_width

        # Check for any events in this slice
        has_event = False
        for task_name in data:
            info = data[task_name]
            if any(start < slice_end and (start + duration) > slice_start for start, duration in info["executions"]):
                has_event = True
                break
            if any(slice_start <= t <= slice_end for t in info["arrivals"] or []):
                has_event = True
                break

        if not has_event:
            continue  # Skip empty slice

        fig, ax = plt.subplots(figsize=(10, 4))

        for i, task_name in enumerate(data):
            y = number_of_tasks - i
            info = data[task_name]

            for start, duration in info["executions"]:
                if start + duration < slice_start or start > slice_end:
                    continue
                actual_start = max(start, slice_start)
                actual_end = min(start + duration, slice_end)
                clipped_duration = actual_end - actual_start
                if clipped_duration > 0:
                    ax.barh(y - 0.25, clipped_duration, left=actual_start, height=0.4,
                            color=info["color"], edgecolor="black")

            for t in info["arrivals"] or []:
                if slice_start <= t <= slice_end:
                    ax.vlines(t, y - 0.5, y + 0.5, color="blue", linewidth=2)

        ax.set_yticks(y_positions)
        ax.set_yticklabels(tasks)
        ax.set_xlabel("Time")
        ax.set_xlim(slice_start, slice_end)
        ax.set_ylim(0.5, number_of_tasks + 0.5)
        ax.grid(True, axis="x", linestyle="--", alpha=0.5)
        ax.set_title(f"{base_name} (slice {slice_index + 1}/{num_slices})")

        plt.tight_layout()
        output_file = os.path.join(output_subdir, f"{base_name}_{slice_start}-{slice_end}.png")
        plt.savefig(output_file)
        plt.close(fig)
        print(f"Saved: {output_file}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Generate time diagram(s) from JSON file(s), skipping empty slices.")
    parser.add_argument("json_file", nargs="?", help="Path to input JSON file (optional)")
    parser.add_argument("--input-dir", default="./results/simulator-data/timing-diagram", help="Directory of JSON files if no file is specified")
    parser.add_argument("--output-dir", default="./results/simulator-plots/timing-diagram", help="Directory to save plots")
    parser.add_argument("--slice-width", type=int, default=400, help="Time units per graph slice")
    args = parser.parse_args()

    if args.json_file:
        generate_timeline(args.json_file, args.output_dir, args.slice_width)
    else:
        print(f"No input file provided, processing all JSON files in {args.input_dir}")
        for json_file in glob(os.path.join(args.input_dir, "*.json")):
            generate_timeline(json_file, args.output_dir, args.slice_width)