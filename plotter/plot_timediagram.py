import json
import os
import matplotlib.pyplot as plt
from glob import glob

# Load JSON file
def load_json(file_path):
    with open(file_path, 'r') as file:
        return json.load(file)

# Create output directory if it doesn't exist
os.makedirs("./graphs", exist_ok=True)

# Slice width in time units
SLICE_WIDTH = 200

for json_file in glob("./results/timediagram/*.json"):
    data = load_json(json_file)
    numberOfTasks = len(data)

    tasks = []
    y_positions = []
    graphLength = 0

    # Determine task names and vertical positions
    for i, taskName in enumerate(data):
        y = numberOfTasks - i
        tasks.append(taskName)
        y_positions.append(y)

        # Also compute max time needed for x-axis
        info = data[taskName]
        for start, duration in info['executions']:
            graphLength = max(graphLength, start + duration)

    # Generate one image per slice
    numSlices = (graphLength + SLICE_WIDTH - 1) // SLICE_WIDTH

    for sliceIndex in range(int(numSlices)):
        sliceStart = sliceIndex * SLICE_WIDTH
        sliceEnd = min(sliceStart + SLICE_WIDTH, graphLength)

        fig, ax = plt.subplots(figsize=(10, 4))

        for i, taskName in enumerate(data):
            y = numberOfTasks - i
            info = data[taskName]

            # Draw bars within this slice only
            for start, duration in info['executions']:
                if start + duration < sliceStart or start > sliceEnd:
                    continue  # skip bars outside slice

                # Clip to slice boundary if needed
                actualStart = max(start, sliceStart)
                actualEnd = min(start + duration, sliceEnd)
                clippedDuration = actualEnd - actualStart

                if clippedDuration > 0:
                    ax.barh(y - 0.25, clippedDuration, left=actualStart, height=0.4, color=info['color'], edgecolor='black')

            # Draw arrivals within this slice
            for t in info['arrivals']:
                if sliceStart <= t <= sliceEnd:
                    ax.vlines(t, y - 0.5, y + 0.5, color='blue', linewidth=2)

        # Axis setup
        ax.set_yticks(y_positions)
        ax.set_yticklabels(tasks)
        ax.set_xlabel("Time")
        ax.set_xlim(sliceStart, sliceEnd)
        ax.set_ylim(0.5, numberOfTasks + 0.5)
        ax.grid(True, axis='x', linestyle='--', alpha=0.5)
        ax.set_title(f"Real-Time Task Schedule (slice {sliceIndex + 1}/{int(numSlices)})")

        plt.tight_layout()

        base_name = os.path.splitext(os.path.basename(json_file))[0]
        output_file = f"./graphs/{base_name}_part{sliceIndex}.png"
        plt.savefig(output_file)
        plt.close(fig)

        print(f"Saved: {output_file}")