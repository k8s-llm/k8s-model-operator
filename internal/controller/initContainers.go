package controller

import (
	llmmodelv1alpha1 "host-llm.io/k8s-model-operator/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	logf "sigs.k8s.io/controller-runtime/pkg/log"
)

const (
	DEFAULT_INIT_CONTAINER_IMAGE   = "busybox"
	DEFAULT_INIT_CONTAINER_VERSION = "latest"
)

// nameEqual returns true if services are equal
/*
func compareInitContainer(initContainer1 []corev1.Container, initContainer2 []corev1.Container) bool {
	return (len(initContainer1) == len(initContainer2))
}*/

// desiredServiceForModel returns a Service object for the Model CR.
func (r *ModelReconciler) desiredInitContainers(model *llmmodelv1alpha1.Model, mountPath string, modelPath string) []corev1.Container {
	roMountPath := mountPath + "/ro/" + modelPath
	rwMountPath := mountPath + "/rw/" + modelPath
	log := logf.Log
	var initContainers []corev1.Container
	log.Info("Creating init container")
	if model.Spec.Provider == llmmodelv1alpha1.OllamaProvider {
		log.Info("Using Ollama provider init container")
		initContainers = []corev1.Container{
			{
				Name:  "setup-ollama",
				Image: DEFAULT_INIT_CONTAINER_IMAGE + ":" + DEFAULT_INIT_CONTAINER_VERSION,
				Command: []string{
					"sh",
					"-c",
					"mkdir -p " + rwMountPath + "; ln -s " + roMountPath + "/blobs " + rwMountPath + "/blobs; cp -a " + roMountPath + "/manifests " + rwMountPath + "/manifests 2>/dev/null || true",
				},
				Env: []corev1.EnvVar{
					{
						Name:  "OLLAMA_MODELS",
						Value: mountPath + "/rw/" + modelPath,
					},
				},

				VolumeMounts: []corev1.VolumeMount{
					{
						MountPath: roMountPath,
						Name:      MODELS_RO_VOLUME,
					},
					{
						MountPath: rwMountPath,
						Name:      OLLAMA_MANIFESTS_VOLUME,
					},
				},
			},
		}
		log.Info("Verifying command", "initContainer[0].Command[2]", initContainers[0].Command[2])
	}
	return (initContainers)

}
