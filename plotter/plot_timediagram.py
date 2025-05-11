import json
import os
import argparse
import matplotlib.pyplot as plt
from glob import glob

def load_json(file_path):
    with open(file_path, 'r') as file:
        return json.load(file)

def generate_timeline(json_file, output_dir="./graphs", slice_width=200):
    data = load_json(json_file)
    numberOfTasks = len(data)

    tasks = []
    y_positions = []
    graphLength = 0

    for i, taskName in enumerate(data):
        y = numberOfTasks - i
        tasks.append(taskName)
        y_positions.append(y)

        info = data[taskName]
        for start, duration in info['executions']:
            graphLength = max(graphLength, start + duration)

    numSlices = int(graphLength + slice_width - 1) // slice_width
    base_name = os.path.splitext(os.path.basename(json_file))[0]
    output_subdir = os.path.join(output_dir, base_name)
    os.makedirs(output_subdir, exist_ok=True)

    for sliceIndex in range(numSlices):
        sliceStart = sliceIndex * slice_width
        # sliceEnd = min(sliceStart + slice_width, graphLength)
        sliceEnd = sliceStart + slice_width

        fig, ax = plt.subplots(figsize=(10, 4))

        for i, taskName in enumerate(data):
            y = numberOfTasks - i
            info = data[taskName]

            for start, duration in info['executions']:
                if start + duration < sliceStart or start > sliceEnd:
                    continue
                actualStart = max(start, sliceStart)
                actualEnd = min(start + duration, sliceEnd)
                clippedDuration = actualEnd - actualStart
                if clippedDuration > 0:
                    ax.barh(y - 0.25, clippedDuration, left=actualStart, height=0.4,
                            color=info['color'], edgecolor='black')

            for t in info['arrivals']:
                if sliceStart <= t <= sliceEnd:
                    ax.vlines(t, y - 0.5, y + 0.5, color='blue', linewidth=2)

        ax.set_yticks(y_positions)
        ax.set_yticklabels(tasks)
        ax.set_xlabel("Time")
        ax.set_xlim(sliceStart, sliceEnd)
        ax.set_ylim(0.5, numberOfTasks + 0.5)
        ax.grid(True, axis='x', linestyle='--', alpha=0.5)
        ax.set_title(f"{base_name} (slice {sliceIndex + 1}/{numSlices})")

        plt.tight_layout()
        output_file = os.path.join(output_subdir, f"{base_name}_part{sliceIndex}.png")
        plt.savefig(output_file)
        plt.close(fig)
        print(f"Saved: {output_file}")

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description="Generate time diagram(s) from JSON file(s)")
    parser.add_argument("json_file", nargs="?", help="Path to input JSON file (optional)")
    parser.add_argument("--input-dir", default="./results/timediagram", help="Directory of JSON files if no file is specified")
    parser.add_argument("--output-dir", default="./graphs", help="Directory to save plots")
    parser.add_argument("--slice-width", type=int, default=400, help="Time units per graph slice")
    args = parser.parse_args()

    if args.json_file:
        generate_timeline(args.json_file, args.output_dir, args.slice_width)
    else:
        print(f"No input file provided, processing all JSON files in {args.input_dir}")
        for json_file in glob(os.path.join(args.input_dir, "*.json")):
            generate_timeline(json_file, args.output_dir, args.slice_width)
