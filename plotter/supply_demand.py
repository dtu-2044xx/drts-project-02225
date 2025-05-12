import json
import matplotlib.pyplot as plt
import os

# Load JSON files
def load_json(file_path):
    with open(file_path, 'r') as file:
        return json.load(file)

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
            plt.plot(x1_values, y1_values, label="Demand", marker="o", linestyle="-")
            plt.plot(x2_values, y2_values, label="Supply", marker="s", linestyle="--")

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
