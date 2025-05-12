import json
import matplotlib.pyplot as plt
import os

# Load JSON files
def load_json(file_path):
    with open(file_path, 'r') as file:
        return json.load(file)

def split_segments(x_vals, y_vals):
    segments = []
    current_x, current_y = [], []
    first_time = x_vals[0]

    for x, y in zip(x_vals, y_vals):
        if current_x and x == first_time:
            # Save and start a new segment
            segments.append((current_x, current_y))
            current_x, current_y = [], []

        current_x.append(x)
        current_y.append(y)

    if current_x:
        segments.append((current_x, current_y))

    return segments

directories = ["analyzer-data/supply-demand","simulator-data/supply-demand"]
for directory in directories:
    results_directory = "./results/"+directory+"/"
    os.makedirs(results_directory.replace("data", "plots"), exist_ok=True)
    for folder,subfolders,files in os.walk(results_directory):
        if folder is not results_directory:
            print("Creating plot for " + folder)
            data1 = load_json(folder+"/demand.json")
            data2 = load_json(folder+"/supply.json")

            try:
                # Extract X and Y values
                x1_values = [item["time"] for item in data1]
                y1_values = [item["value"] for item in data1]

                x2_values = [item["time"] for item in data2]
                y2_values = [item["value"] for item in data2]
            except TypeError:
                continue

            # Plot both datasets
            plt.figure(figsize=(10, 5))
            for i, (seg_x, seg_y) in enumerate(split_segments(x1_values, y1_values)):
                plt.plot(
                    seg_x,
                    seg_y,
                    color="tab:blue",
                    label="Demand" if i == 0 else "",  # label only once
                    marker="o",
                    linestyle="-"
                )
            for i, (seg_x, seg_y) in enumerate(split_segments(x2_values, y2_values)):
                plt.plot(
                    seg_x,
                    seg_y,
                    color="tab:orange",
                    label="Supply" if i == 0 else "",  # label only once
                    marker="s",
                    linestyle="--"
                )

            # Customize plot
            plt.xlabel("Time")
            plt.ylabel("Resource supply / demand")
            plt.title(folder)
            plt.legend()
            plt.grid()

            # Save the plot
            path = folder.replace("data", "plots")
            plt.savefig(path +".png", format="png") 
            plt.close()
