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

# Iterate over all JSON files in the target directory
for json_file in glob("./results/timediagram/*.json"):
    data = load_json(json_file)
    numberOfTasks = len(data)

    # Task names and y positions
    tasks = []
    y_positions = []

    fig, ax = plt.subplots(figsize=(10, 4))
    graphLength = 0

    for i, taskName in enumerate(data):
        y = numberOfTasks - i
        tasks.append(taskName)
        y_positions.append(y)

        info = data[taskName]

        # Plot execution bars
        for start, duration in info['executions']:
            ax.barh(y - 0.25, duration, left=start, height=0.4, color=info['color'], edgecolor='black')
            graphLength = max(graphLength, start + duration)

        # Plot arrival lines
        for t in info['arrivals']:
            ax.vlines(t, y - 0.5, y + 0.5, color='blue', linewidth=2)

    # Task labels
    ax.set_yticks(y_positions)
    ax.set_yticklabels(tasks)
    ax.set_xlabel("Time")
    ax.set_xlim(0, graphLength / 8)
    ax.set_ylim(0.5, numberOfTasks + 0.5)
    ax.grid(True, axis='x', linestyle='--', alpha=0.5)
    ax.set_title("Real-Time Task Schedule")

    plt.tight_layout()

    # Build output filename based on input file
    base_name = os.path.splitext(os.path.basename(json_file))[0]
    output_file = f"./graphs/{base_name}.png"
    plt.savefig(output_file)
    plt.close(fig)

    print(f"Saved: {output_file}")