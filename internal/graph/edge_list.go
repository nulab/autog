package graph

type EdgeList []*Edge

func (list *EdgeList) Add(e *Edge) {
	if list == nil {
		return
	}
	*list = append(*list, e)
}

func (list *EdgeList) Remove(e *Edge) {
	if list == nil {
		return
	}
	for i := 0; i < len(*list); i++ {
		if (*list)[i] == e {
			*list = append((*list)[:i], (*list)[i+1:]...)
			i--
		}
	}
}
