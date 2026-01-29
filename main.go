package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/util/homedir"
)

type NetworkPod struct {
	Name string
	IP   string
}

func main() {
	var kubeconfig *string
	// recommentHomeDir := clientcmd.RecommendedHomeDir
	if home := homedir.HomeDir(); home != "" {
		kubeconfig = flag.String("kubeconfig", filepath.Join(home, ".kube", "config"), "(optional) absolute path to the kubeconfig file")
	} else {
		kubeconfig = flag.String("kubeconfig", "", "absolute path to the kubeconfig file")
	}

	serviceName := flag.String("service-name", "", "Service name for get info about")
	namespace := flag.String("namespace", "", "Namespace")

	flag.Parse()

	config, err := clientcmd.BuildConfigFromFlags("", *kubeconfig)
	if err != nil {
		fmt.Printf("Error build kubeconfig: %v\n", err)
		os.Exit(1)
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		fmt.Printf("Error creating clientset from config: %v\n", err)
		os.Exit(1)
	}

	if *serviceName == "" {
		services, err := clientset.CoreV1().Services(*namespace).List(context.TODO(), metav1.ListOptions{})

		if err != nil {
			fmt.Printf("Error listing services: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("There are %d services in the cluster\n", len(services.Items))

		for _, svc := range services.Items {
			fmt.Println(svc.Name + " - " + svc.Namespace + " - " + string(svc.Spec.Type))
		}
	} else {
		ns := *namespace
		if ns == "" {
			ns = "default"
		}
		service, err := clientset.CoreV1().Services(ns).Get(context.TODO(), *serviceName, metav1.GetOptions{})
		if err != nil {
			fmt.Printf("Error get service: %v\n", err)
			os.Exit(1)
		}

		// endpoints, err := clientset.CoreV1().Endpoints(ns).Get(context.TODO(), *serviceName, metav1.GetOptions{})
		slices, err := clientset.DiscoveryV1().EndpointSlices(ns).List(context.TODO(), metav1.ListOptions{
			LabelSelector: "kubernetes.io/service-name=" + *serviceName,
		})
		if err != nil {
			fmt.Printf("Error get endpoints: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Service: %s (%s)\n", service.Name, service.Spec.Type)
		fmt.Printf("Namespace: %s\n", ns)
		fmt.Printf("Type: %s\n\n", service.Spec.Type)

		if service.Spec.Type == "LoadBalancer" {
			fmt.Printf("LoadBalancer Status:\n")
			if len(service.Status.LoadBalancer.Ingress) > 0 {
				for _, ingress := range service.Status.LoadBalancer.Ingress {
					if ingress.IP != "" {
						fmt.Printf("  External IP: %s\n", ingress.IP)
					} else if ingress.Hostname != "" {
						fmt.Printf("  External Hostname: %s\n", ingress.Hostname)
					}
				}
			} else {
				fmt.Printf("  Status: Pending\n")
			}
		}

		var readyPods, unreadyPods []NetworkPod
		fmt.Printf("Endpoints:\n")

		if len(slices.Items) == 0 {
			fmt.Printf("  No endpoints found (no pods match service selector)\n")
			os.Exit(0)
		}

		for _, s := range slices.Items {
			for _, ep := range s.Endpoints {
				ready := ep.Conditions.Ready == nil || *ep.Conditions.Ready
				for _, addr := range ep.Addresses {
					podName := addr
					if ep.TargetRef != nil && ep.TargetRef.Name != "" {
						podName = ep.TargetRef.Name
					}
					if ready {
						readyPods = append(readyPods, NetworkPod{
							Name: podName,
							IP:   addr,
						})
					} else {
						unreadyPods = append(unreadyPods, NetworkPod{
							Name: podName,
							IP:   addr,
						})
					}
				}
			}
		}

		fmt.Printf("  Ready pods: %d\n", len(readyPods))
		for _, pod := range readyPods {
			fmt.Printf("    - %s (%s)\n", pod.Name, pod.IP)
		}

		fmt.Printf("  Not ready pods: %d\n", len(unreadyPods))
		for _, pod := range unreadyPods {
			fmt.Printf("    - %s (%s)\n", pod.Name, pod.IP)
		}

		nps, err := clientset.NetworkingV1().NetworkPolicies(ns).List(context.TODO(), metav1.ListOptions{})
		if err != nil {
			fmt.Printf("Error get NetworkPolicty %v\n", err)
			os.Exit(1)
		}

		sel := labels.SelectorFromSet(labels.Set(service.Spec.Selector))
		pods, err := clientset.CoreV1().Pods(ns).List(context.TODO(), metav1.ListOptions{
			LabelSelector: sel.String(),
		})
		if err != nil {
			fmt.Printf("Error get pods lables: %v\n", err)
			os.Exit(1)
		}

		for _, np := range nps.Items {
			isMatched := false
			npSel, err := metav1.LabelSelectorAsSelector(&np.Spec.PodSelector)
			if err != nil {
				fmt.Printf("Error get selector of Network Policy %v", err)
				continue
			}
			for _, pod := range pods.Items {
				if npSel.Matches(labels.Set(pod.Labels)) {
					isMatched = true
					break
				}
			}

			if !isMatched {
				continue
			}

			fmt.Printf("NetworkPolicy: %s\n", np.Name)

			fmt.Printf("  Ingress:\n")

			if len(np.Spec.Ingress) == 0 {
				fmt.Printf("    DENY ALL\n")
			}

			// Check for {}
			isAllowAll := false
			for _, ingress := range np.Spec.Ingress {
				if len(ingress.Ports) == 0 && len(ingress.From) == 0 {
					isAllowAll = true
					break
				}
			}

			if isAllowAll {
				fmt.Printf("    ALLOW ALL (rule: {})\n")
			} else {
				for _, ingress := range np.Spec.Ingress {

					for _, port := range ingress.Ports {
						if port.Port != nil {
							fmt.Printf("    Port: %s\n", port.Port.String())
						}
					}
					if len(ingress.From) > 0 {
						fmt.Printf("    From:\n")
					}
					for _, from := range ingress.From {
						if from.PodSelector != nil {
							fmt.Printf("      PodSelector: ")
							for k, v := range from.PodSelector.MatchLabels {
								fmt.Printf("%v=%v ", k, v)
							}
							fmt.Printf("\n")
						}

						if from.NamespaceSelector != nil {
							fmt.Printf("      NamespaceSelector: ")
							for k, v := range from.NamespaceSelector.MatchLabels {
								fmt.Printf("%v=%v ", k, v)
							}
							fmt.Printf("\n")

						}

						if from.IPBlock != nil {
							fmt.Printf("      IPBlock %s\n", from.IPBlock.CIDR)
						}
					}

					fmt.Printf("\n")
				}
			}
		}
	}
}
